package main

// One sign-in for callerwhale.com and app.callerwhale.com. Each site keeps its own session (they are different origins), and the sessions
// of one browser form a family: the first one, and the others with it as parent_id. Signing out of one signs all of them out.
//
// The browser also holds a cookie that stands for the family. Only this service's own address gets it and no script can read it, so
// neither site (nor a script running in one) sees more than its own session. A site that has no session asks POST /v1/sessions/browser,
// and the cookie gives it one for the same person. Desktop apps and "not my device" sign-ins never get a cookie: theirs end with the
// window or the tab.

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// __Host-: the browser takes it only over HTTPS, for this address alone, so another subdomain can neither read nor plant it.
const browserCookie = "__Host-cw-browser"

// familyOf is every session of the same browser sign-in as the session $2, for the WHERE of an UPDATE whose first value is the time.
const familyOf = `(id = $2 OR parent_id = $2 OR id = (SELECT parent_id FROM sessions WHERE id = $2) OR parent_id = (SELECT parent_id FROM sessions WHERE id = $2))`

// endFamily signs out a session and the others of the same browser.
func (s *server) endFamily(ctx context.Context, sid string) (int64, error) {
	done, err := s.db.Exec(ctx, "UPDATE sessions SET revoked_at = $1 WHERE revoked_at IS NULL AND "+familyOf, now(), sid)
	return done.RowsAffected(), err
}

// family is the live sign-in of one browser.
type family struct {
	root, userID, provider string
	fbRefresh              *string
	shared                 bool  // some session is on a shared device
	mfa, mfaAt             int64 // the newest second step any of them passed
	started, expires       int64 // when the person last signed in, and when that ends
	lastSeen               int64
}

func (s *server) familyBy(ctx context.Context, root string) (*family, error) {
	f := family{root: root}
	var userID, provider *string
	var mfa, mfaAt, started, expires, lastSeen *int64
	var shared *bool
	err := s.db.QueryRow(ctx, `SELECT min(user_id), min(provider), (array_agg(fb_refresh ORDER BY last_seen_at DESC) FILTER (WHERE fb_refresh IS NOT NULL))[1],
		bool_or(kind = 'shared'), max(mfa_passed), max(mfa_at) FILTER (WHERE mfa_passed = 1), max(created_at), max(expires_at), max(last_seen_at)
		FROM sessions WHERE (id = $1 OR parent_id = $1) AND revoked_at IS NULL AND expires_at > $2`, root, now()).
		Scan(&userID, &provider, &f.fbRefresh, &shared, &mfa, &mfaAt, &started, &expires, &lastSeen)
	if err != nil || userID == nil {
		return nil, err
	}
	f.userID, f.provider, f.shared = *userID, deref(provider), *shared
	f.mfa, f.started, f.expires, f.lastSeen = *mfa, *started, *expires, *lastSeen
	if mfaAt != nil {
		f.mfaAt = *mfaAt
	}
	return &f, nil
}

type browserBody struct {
	Fresh bool `json:"fresh"` // the person has just signed in here: this sign-in replaces another one in the browser
}

// browserSession is POST /v1/sessions/browser: the two sites of one browser agree on who is signed in. The answer's state is "kept" (the
// caller's session stands), "joined" (with tokens: the browser is signed in as this person) or "none" (nobody is).
func (s *server) browserSession(w http.ResponseWriter, r *http.Request) error {
	// The cookie comes along by itself, so only our own pages may use it.
	if !slices.Contains(s.cfg.allowedOrigins, r.Header.Get("Origin")) {
		return forbidden("This page cannot ask for a sign-in.")
	}
	var body browserBody
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	ctx := r.Context()

	// Who the caller is, if anybody.
	var mine *family
	c, err := s.person(r)
	if err == nil {
		var root, kind string
		if err := s.db.QueryRow(ctx, "SELECT COALESCE(parent_id, id), kind FROM sessions WHERE id = $1", c.SID).Scan(&root, &kind); err != nil {
			return err
		}
		if kind == "desktop" {
			return keptBrowser(w)
		}
		if mine, err = s.familyBy(ctx, root); err != nil {
			return err
		}
	} else if !errors.Is(err, errUnauthenticated) {
		return err
	}

	// Who the browser's cookie stands for, if anybody.
	var theirs *family
	var oldHash string
	if cookie, err := r.Cookie(browserCookie); err == nil && cookie.Value != "" {
		oldHash = sha256Hex(cookie.Value)
		var root string
		err := s.db.QueryRow(ctx, "SELECT root_sid FROM browser_sign_ins WHERE token_hash = $1 AND expires_at > $2", oldHash, now()).Scan(&root)
		if err == nil {
			theirs, err = s.familyBy(ctx, root)
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}

	switch {
	case mine == nil && theirs == nil:
		if oldHash != "" {
			s.forgetBrowser(ctx, w, oldHash)
		}
		writeJSON(w, http.StatusOK, map[string]any{"state": "none"})
		return nil
	case mine == nil:
		return s.joinBrowser(ctx, w, theirs, oldHash)
	case theirs == nil:
		if mine.shared {
			return keptBrowser(w)
		}
		return s.rememberBrowser(ctx, w, mine, oldHash)
	case mine.userID == theirs.userID:
		if mine.shared {
			return keptBrowser(w)
		}
		// The same person signed in on both sites separately: from now on it is one sign-in.
		if mine.root != theirs.root {
			if _, err := s.db.Exec(ctx, "UPDATE sessions SET parent_id = $1 WHERE id = $2 OR parent_id = $2", theirs.root, mine.root); err != nil {
				return err
			}
			theirs.expires = max(theirs.expires, mine.expires)
		}
		if body.Fresh {
			return s.rememberBrowser(ctx, w, theirs, oldHash) // lasts as long as the newest sign-in
		}
		return keptBrowser(w)
	case body.Fresh:
		// Somebody else has just signed in: the person before them is signed out of both sites.
		if _, err := s.endFamily(ctx, theirs.root); err != nil {
			return err
		}
		if mine.shared {
			s.forgetBrowser(ctx, w, oldHash)
			return keptBrowser(w)
		}
		return s.rememberBrowser(ctx, w, mine, oldHash)
	case mine.shared:
		return keptBrowser(w) // a tab of its own, on purpose
	default:
		// This site still has an older person; the other site's sign-in is the newer one.
		if _, err := s.endFamily(ctx, mine.root); err != nil {
			return err
		}
		return s.joinBrowser(ctx, w, theirs, oldHash)
	}
}

func keptBrowser(w http.ResponseWriter) error {
	writeJSON(w, http.StatusOK, map[string]any{"state": "kept"})
	return nil
}

// rememberBrowser gives the browser a cookie for this family, a new one each time.
func (s *server) rememberBrowser(ctx context.Context, w http.ResponseWriter, f *family, oldHash string) error {
	token, hash := newSecret()
	if _, err := s.db.Exec(ctx, "INSERT INTO browser_sign_ins (token_hash, root_sid, expires_at) VALUES ($1, $2, $3)", hash, f.root, f.expires); err != nil {
		return err
	}
	_, _ = s.db.Exec(ctx, "DELETE FROM browser_sign_ins WHERE token_hash = $1 OR expires_at < $2", oldHash, now())
	http.SetCookie(w, &http.Cookie{Name: browserCookie, Value: token, Path: "/", MaxAge: int(f.expires - now()), Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	return keptBrowser(w)
}

func (s *server) forgetBrowser(ctx context.Context, w http.ResponseWriter, hash string) {
	_, _ = s.db.Exec(ctx, "DELETE FROM browser_sign_ins WHERE token_hash = $1", hash)
	http.SetCookie(w, &http.Cookie{Name: browserCookie, Value: "", Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

// joinBrowser opens a session for the caller in the browser's sign-in. It is the same sign-in, not a new one: it ends when that one
// ends, and keeps when the person signed in and passed their second step.
func (s *server) joinBrowser(ctx context.Context, w http.ResponseWriter, f *family, oldHash string) error {
	u, err := s.userBy(ctx, "id", f.userID)
	if err != nil {
		return err
	}
	// Idle on every site past the agencies' limit, the person signs in again (D244). This page was just opened or looked at, so only the
	// sessions' own last use counts.
	if u == nil || u.disabled || s.tooIdle(ctx, f.userID, f.lastSeen, 0, false) {
		s.forgetBrowser(ctx, w, oldHash)
		writeJSON(w, http.StatusOK, map[string]any{"state": "none"})
		return nil
	}
	passed := f.mfa == 1 && !s.secondStepStale(ctx, u.id, f.mfaAt)
	mfa := int64(0)
	var mfaAt *int64
	if passed {
		mfa, mfaAt = 1, &f.mfaAt
	}
	id := uuid.NewString()
	refresh, refreshHash := newSecret()
	// Only while the family is still signed in: a sign-out that happens meanwhile wins.
	done, err := s.db.Exec(ctx, `INSERT INTO sessions (id, user_id, refresh_hash, kind, mfa_passed, created_at, last_seen_at, expires_at, provider, fb_refresh, mfa_at, parent_id)
		SELECT $1, $2, $3, 'browser', $4, $5, $6, $7, $8, $9, $10, $11 WHERE EXISTS (SELECT 1 FROM sessions WHERE (id = $11 OR parent_id = $11) AND revoked_at IS NULL)`,
		id, u.id, refreshHash, mfa, f.started, now(), f.expires, f.provider, f.fbRefresh, mfaAt, f.root)
	if err != nil {
		return err
	}
	if done.RowsAffected() == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"state": "none"})
		return nil
	}
	s.noteDevice(ctx, u, id)
	reply, err := s.tokens(u, id, passed, f.provider, f.started, refresh)
	if err != nil {
		return err
	}
	reply["state"] = "joined"
	writeJSON(w, http.StatusOK, reply)
	return nil
}
