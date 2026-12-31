package telnyx

// Time is counted only while somebody works (D451). The CRM says every minute that it is open and how long its person has done nothing
// in it. Two things end their work without their choosing it, both from when they stopped, so the time since is never counted:
//   - the CRM puts them on Break after the agency's minutes with no activity (PUT /api/v1/status with idle_seconds);
//   - nothing is heard from the CRM any more (closed, asleep, signed out elsewhere, no connection): they go Off (offWhoLeft).

import (
	"context"
	"log"
	"time"
)

const (
	// appGone is how long the CRM may be silent. Off is from when they stopped, so waiting costs nobody a minute, and a deploy, a
	// weak connection or this service being down must not send away people who are working.
	appGone     = 30 * time.Minute
	longestIdle = 24 * time.Hour
	// longestStatus is what the CRM counts of one status at most (maxStretch there): how long one is kept from an app from before
	// this, which does not say that it is open.
	longestStatus = 12 * time.Hour
)

// idleTime is how long the CRM says nothing was done in it.
func idleTime(seconds int64) (time.Duration, error) {
	if seconds < 0 {
		return 0, bad("idle_seconds is 0 or more.")
	}
	return time.Duration(min(seconds, int64(longestIdle/time.Second))) * time.Second, nil
}

// atWork is POST /api/v1/status/seen {idle_seconds}: the person's CRM is open, and this long ago they last did something in it. Their
// status comes back, so a page that slept, or another tab changed, learns it.
func (s *server) atWork(ctx context.Context, sc scope, idle time.Duration) (personStatus, error) {
	now := s.now()
	if _, err := s.st.db.Exec(ctx, `UPDATE agent_status SET seen_at = $3, active_at = greatest(active_at, $4) WHERE org_id = $1 AND user_id = $2`,
		sc.orgID, sc.userID, now, now.Add(-idle)); err != nil {
		return personStatus{}, err
	}
	return s.ownStatus(ctx, sc)
}

func (s *server) ownStatus(ctx context.Context, sc scope) (personStatus, error) {
	mine, err := s.statusesOf(ctx, sc.orgID, []string{sc.userID})
	if err != nil {
		return personStatus{}, err
	}
	return mine[0], nil
}

// idleBreak puts someone who has done nothing for this long on Break, from when they stopped. Nothing changes for someone no longer
// Taking calls or in a Meeting, on a call, or at work in another window since.
func (s *server) idleBreak(ctx context.Context, sc scope, idle time.Duration) (personStatus, error) {
	mine, err := s.atWork(ctx, sc, idle) // the CRM is open, whatever comes of this
	if err != nil || mine.Status == "on_call" {
		return mine, err
	}
	at := s.now().Add(-idle)
	if _, err := s.st.db.Exec(ctx, `WITH stopped AS (UPDATE agent_status SET status = 'break', updated_at = greatest(updated_at, $3::timestamptz)
			WHERE org_id = $1 AND user_id = $2 AND status IN ('available', 'meeting') AND (status = 'meeting' OR greatest(active_at, updated_at) < $3::timestamptz + interval '1 minute')
			RETURNING updated_at)
		INSERT INTO waiting_statuses (org_id, user_id, status, at) SELECT $1::uuid, $2::uuid, 'break', updated_at FROM stopped`, sc.orgID, sc.userID, at); err != nil {
		return personStatus{}, err
	}
	if err := s.sendStatuses(ctx, sc.orgID, sc.userID); err != nil {
		log.Printf("WARN telling the CRM a status change: %v", err)
	}
	return s.ownStatus(ctx, sc)
}

// offWhoLeft sends Off everyone Taking calls or in a Meeting whose CRM has not been heard from for appGone: from their last activity,
// or for a Meeting, where they need not touch the CRM, from when it was last open. Someone on a call is left until it ends. Of an app
// that never said it is open, a status ends after longestStatus.
func (s *server) offWhoLeft(ctx context.Context) error {
	limit, oldest := s.now().Add(-appGone), s.now().Add(-longestStatus)
	rows, err := s.st.db.Query(ctx, `SELECT org_id::text, user_id::text FROM agent_status WHERE status IN ('available', 'meeting') AND (seen_at < $1 OR (seen_at IS NULL AND updated_at < $2)) LIMIT 500`, limit, oldest)
	if err != nil {
		return err
	}
	type person struct{ org, user string }
	var gone []person
	for rows.Next() {
		var p person
		if err := rows.Scan(&p.org, &p.user); err != nil {
			rows.Close()
			return err
		}
		gone = append(gone, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range gone {
		status, err := s.statusOf(ctx, p.org, p.user)
		if err != nil {
			return err
		}
		if status == "on_call" {
			continue
		}
		// Heard from again since they were read: they stay.
		if _, err := s.st.db.Exec(ctx, `WITH stopped AS (UPDATE agent_status SET status = 'off', updated_at = CASE WHEN seen_at IS NULL THEN updated_at + $5 * interval '1 second' ELSE greatest(updated_at, CASE WHEN status = 'meeting' THEN seen_at ELSE active_at END) END
				WHERE org_id = $1 AND user_id = $2 AND status IN ('available', 'meeting') AND (seen_at < $3 OR (seen_at IS NULL AND updated_at < $4)) RETURNING updated_at)
			INSERT INTO waiting_statuses (org_id, user_id, status, at) SELECT $1::uuid, $2::uuid, 'off', updated_at FROM stopped`, p.org, p.user, limit, oldest, longestStatus.Seconds()); err != nil {
			return err
		}
		if err := s.sendStatuses(ctx, p.org, p.user); err != nil {
			log.Printf("WARN telling the CRM a status change: %v", err)
		}
	}
	return nil
}
