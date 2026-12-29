package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// streamingRouter plays OpenRouter writing its answer piece by piece; end is what comes after the last one.
func streamingRouter(t *testing.T, end string, pieces ...string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ask struct{ Stream bool }
		_ = json.NewDecoder(r.Body).Decode(&ask)
		if !ask.Stream {
			t.Error("the answer was not asked for as it is written")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": OPENROUTER PROCESSING\n\n")
		for _, piece := range pieces {
			raw, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": piece}}}})
			fmt.Fprintf(w, "data: %s\n\n", raw)
			w.(http.Flusher).Flush()
		}
		fmt.Fprint(w, end)
	}))
	t.Cleanup(srv.Close)
	return srv
}

const wholeEnd = "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":1200,\"completion_tokens\":80,\"cost\":0.000431}}\n\ndata: [DONE]\n\n"

// streamed asks as the page does and returns the pieces that came, and the last event.
func streamed(t *testing.T, s *server, path, token string, body map[string]any) (string, string, map[string]any) {
	t.Helper()
	srv := httptest.NewServer(s.handler())
	defer srv.Close()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	all, _ := io.ReadAll(res.Body)
	kind := res.Header.Get("Content-Type")
	var words strings.Builder
	last := map[string]any{}
	if !strings.HasPrefix(kind, "text/event-stream") {
		_ = json.Unmarshal(all, &last)
		return kind, "", last
	}
	for _, event := range strings.Split(strings.TrimSpace(string(all)), "\n\n") {
		last = map[string]any{}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(event, "data: ")), &last); err != nil {
			t.Fatalf("%q: %v", event, err)
		}
		if text, ok := last["more"].(string); ok {
			words.WriteString(text)
		}
	}
	return kind, words.String(), last
}

const hardQuestion = "Can two callers share one Do Not Call list across several campaigns without extra setup, and how does that differ between the plans?"

func chatBody() map[string]any {
	return map[string]any{"messages": say(hardQuestion), "page": "/features", "stream": true}
}

func TestTheAIsWordsArriveAsTheyAreWritten(t *testing.T) {
	router := streamingRouter(t, wholeEnd, " Yes, two", " callers share", " one list", " across every", " campaign", " of the agency", ".")
	s := newTestServer(t, map[string]string{"OPENROUTER_API_KEY": "test-key", "OPENROUTER_URL": router.URL})
	kind, words, last := streamed(t, s, "/v1/chat", "", chatBody())
	whole := "Yes, two callers share one list across every campaign of the agency."
	if !strings.HasPrefix(kind, "text/event-stream") || words == "" || !strings.HasPrefix(whole, words) || replyOf(last) != whole || last["source"] != "ai" {
		t.Fatalf("%s %q %v", kind, words, last)
	}
}

func TestNothingIsShownThatTheFinishedAnswerWouldNotSay(t *testing.T) {
	filler := " and then a few more plain words follow here"
	for name, c := range map[string]struct {
		pieces       []string
		never, whole string
	}{
		"a price":           {[]string{"Our Team plan is", " 49", " dollars", " a month", filler}, "49", noPrice},
		"a price by seat":   {[]string{"That one costs about", " 12", " per", " seat", filler}, "12", noPrice},
		"another's address": {[]string{"Look at the page", " https://evil.exam", "ple/pay", " to pay", filler}, "evil", "Look at the page [link removed] to pay" + filler},
		"a card's tag":      {[]string{"Here is every plan we have now.", filler, "\n[", "[card:pl", "ans]]"}, "[", "Here is every plan we have now." + filler},
	} {
		s := newTestServer(t, map[string]string{"OPENROUTER_API_KEY": "test-key", "OPENROUTER_URL": streamingRouter(t, wholeEnd, c.pieces...).URL})
		_, words, last := streamed(t, s, "/v1/chat", "", chatBody())
		if strings.Contains(words, c.never) || replyOf(last) != c.whole {
			t.Errorf("%s: shown %q, then %q", name, words, replyOf(last))
		}
	}
}

func TestAnAnswerThatBreaksOffIsReplaced(t *testing.T) {
	for name, end := range map[string]string{
		"the connection closed": "",
		"the provider failed":   "data: {\"error\":{\"code\":502,\"message\":\"x\"},\"choices\":[{\"delta\":{\"content\":\"\"},\"finish_reason\":\"error\"}]}\n\n",
	} {
		router := streamingRouter(t, end, "Two callers may share one list across", " every campaign of", " the agency they")
		s := newTestServer(t, map[string]string{"OPENROUTER_API_KEY": "test-key", "OPENROUTER_URL": router.URL})
		_, words, last := streamed(t, s, "/v1/chat", "", chatBody())
		if words == "" || !strings.Contains(replyOf(last), "rather not guess") {
			t.Errorf("%s: %q %v", name, words, last)
		}
	}
}

func TestAnswersThatAreNotStreamedStayPlainJSON(t *testing.T) {
	// From the script, and from a provider that answers whole.
	router, _, _ := fakeRouter(t, "Every plan has it.", 200)
	s := newTestServer(t, map[string]string{"OPENROUTER_API_KEY": "test-key", "OPENROUTER_URL": router.URL})
	if kind, _, last := streamed(t, s, "/v1/chat", "", chatBody()); !strings.HasPrefix(kind, "application/json") || replyOf(last) != "Every plan has it." {
		t.Fatalf("%s %v", kind, last)
	}
	if kind, _, last := streamed(t, s, "/v1/chat", "", map[string]any{"messages": say("is there a free trial?"), "page": "/", "stream": true}); !strings.HasPrefix(kind, "application/json") || last["source"] != "scripted" {
		t.Fatalf("%s %v", kind, last)
	}
}

func TestADraftForSupportArrivesAsItIsWritten(t *testing.T) {
	token := strings.Repeat("k", 32)
	router := streamingRouter(t, wholeEnd, "Hello, thank you", " for writing to", " us about the", " import. A person", " will look today.")
	s := newTestServer(t, map[string]string{"OPENROUTER_API_KEY": "test-key", "OPENROUTER_URL": router.URL, "AGENT_TOKEN": token})
	s.now = time.Now
	kind, words, last := streamed(t, s, "/v1/agent/complete", token, map[string]any{"task": "support_reply", "facts": "x", "stream": true})
	used, _ := last["usage"].(map[string]any)
	if !strings.HasPrefix(kind, "text/event-stream") || words == "" || last["text"] != "Hello, thank you for writing to us about the import. A person will look today." || used["cost_micros"] != 431.0 {
		t.Fatalf("%s %q %v", kind, words, last)
	}
}
