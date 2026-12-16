package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

// postA2UI is a page that can draw A2UI asking, with a pressed button when action is not nil.
func postA2UI(s *server, messages []message, action obj) (int, map[string]any) {
	return postAs(s, "", messages, action)
}

func postAs(s *server, audience string, messages []message, action obj) (int, map[string]any) {
	a2ui := obj{"audience": audience, "capabilities": obj{"1.0": obj{"supportedCatalogIds": []string{a2uiCatalog}}}}
	if action != nil {
		a2ui["message"] = obj{"version": "1.0", "action": action}
	}
	body, _ := json.Marshal(obj{"messages": messages, "page": "/pricing", "a2ui": a2ui})
	rec := httptest.NewRecorder()
	s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/chat", bytes.NewReader(body)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// surfaceOf returns the surface's components by id, after checking that every child named is there and that there is a root.
func surfaceOf(t *testing.T, out map[string]any) (map[string]map[string]any, map[string]any) {
	t.Helper()
	list, _ := out["answer"].(map[string]any)["a2ui"].([]any)
	if len(list) != 1 {
		t.Fatalf("want one A2UI message, got %v", out["answer"])
	}
	m := list[0].(map[string]any)
	create, _ := m["createSurface"].(map[string]any)
	if m["version"] != "1.0" || create == nil || create["catalogId"] != a2uiCatalog || create["surfaceId"] == "" {
		t.Fatalf("not an A2UI 1.0 surface: %v", m)
	}
	byID := map[string]map[string]any{}
	for _, c := range create["components"].([]any) {
		c := c.(map[string]any)
		byID[c["id"].(string)] = c
	}
	if byID["root"] == nil {
		t.Fatal("a surface needs a root")
	}
	for id, c := range byID {
		children, _ := c["children"].([]any)
		if child, ok := c["child"]; ok {
			children = append(children, child)
		}
		for _, child := range children {
			if byID[child.(string)] == nil {
				t.Errorf("%s names a child that is not there: %v", id, child)
			}
		}
	}
	return byID, create["dataModel"].(map[string]any)
}

func TestAPageThatCannotDrawA2UIGetsTheWordsAlone(t *testing.T) {
	s := newTestServer(t, map[string]string{})
	_, out := post(s, "1.1.1.1", say("Which plan fits me?"), "/")
	a := out["answer"].(map[string]any)
	if a["a2ui"] != nil || len(a["suggestions"].([]any)) != 4 {
		t.Fatalf("an older page must get what it always got: %v", a)
	}
}

func TestThePlanFinderLeadsToAPlanAndThenToAMeeting(t *testing.T) {
	s := newTestServer(t, map[string]string{})
	_, out := postA2UI(s, say("Which plan fits me?"), nil)
	byID, _ := surfaceOf(t, out)
	if byID["people"]["component"] != "ChoicePicker" || byID["find"]["@checks"] == nil {
		t.Fatalf("the finder asks how many people, and its button waits for the answer: %v", byID)
	}
	if out["answer"].(map[string]any)["suggestions"] != nil {
		t.Error("the form replaces the suggestions that asked the same thing")
	}
	for people, plan := range map[string]string{"1": "solo", "2": "duo", "3": "team", "11": "team"} {
		code, out := postA2UI(s, say("Show me the plan that fits"), obj{"name": "find_plan", "context": obj{"people": []string{people}, "pay": []string{"yearly"}}})
		if code != http.StatusOK {
			t.Fatalf("%s people: %d %v", people, code, out)
		}
		byID, data := surfaceOf(t, out)
		if byID["card"]["plan"] != plan || data["pay"].([]any)[0] != "yearly" {
			t.Errorf("%s people got %v paid %v", people, byID["card"], data["pay"])
		}
	}
	_, out = postA2UI(s, say("I would like the Team plan"), obj{"name": "arrange_meeting", "context": obj{"plan": "team", "pay": []string{"yearly"}}})
	byID, _ = surfaceOf(t, out)
	if byID["people"] == nil || byID["go"]["action"].(map[string]any)["functionCall"] == nil {
		t.Errorf("a team is asked how many they are, and the form is filled inside the page: %v", byID)
	}
}

func TestAPriceQuestionShowsThePlansButTheServiceNeverSendsAPrice(t *testing.T) {
	s := newTestServer(t, map[string]string{})
	_, out := postA2UI(s, say("How much does it cost?"), nil)
	byID, _ := surfaceOf(t, out)
	for _, plan := range []string{"solo", "duo", "team"} {
		if byID["card_"+plan] == nil {
			t.Errorf("%s is missing", plan)
		}
	}
	if raw, _ := json.Marshal(out); pricePattern.Match(raw) {
		t.Errorf("the page fills in prices, this service never does: %s", raw)
	}
}

func TestAButtonThisServiceNeverOfferedIsRefused(t *testing.T) {
	s := newTestServer(t, map[string]string{})
	for _, action := range []obj{
		{"name": "delete_everything", "context": obj{}},
		{"name": "arrange_meeting", "context": obj{"plan": "pro"}},
		{"name": "arrange_meeting", "context": obj{"plan": "<script>"}},
		{"name": "find_plan", "context": obj{"people": []string{}}},
		{"name": "find_plan"},
	} {
		if code, _ := postA2UI(s, say("x"), action); code != http.StatusBadRequest {
			t.Errorf("%v got %d", action, code)
		}
	}
}

func TestTheAIMayPickACardButNeverWriteOne(t *testing.T) {
	ask := []message{{Role: "user", Content: "We are a small family business that buys houses, what would you suggest for somebody like us?"}}
	for reply, kind := range map[string]string{
		"Tell me a little more.\n[[card:finder]]":               "finder",
		"These are open now.\n[[card:plans]]":                   "plans",
		"Try this.\n[[card:meeting]]":                           "",
		`Look: {"createSurface":{"surfaceId":"x"}} [[card:no]]`: "",
	} {
		router, _, seen := fakeRouter(t, reply, 200)
		s := newTestServer(t, map[string]string{"OPENROUTER_API_KEY": "test-key", "OPENROUTER_URL": router.URL})
		_, out := postA2UI(s, ask, nil)
		a := out["answer"].(map[string]any)
		if strings.Contains(a["reply"].(string), "[[") {
			t.Errorf("the card request must not be shown: %q", a["reply"])
		}
		list, _ := a["a2ui"].([]any)
		if (kind == "") != (len(list) == 0) {
			t.Errorf("%q: got %d surfaces, want kind %q", reply, len(list), kind)
		}
		if raw, _ := json.Marshal(*seen); !strings.Contains(string(raw), "[[card:finder]]") {
			t.Error("the AI must be told which cards there are")
		}
		if _, out = post(s, "9.9.9.9", ask, "/"); strings.Contains(replyOf(out), "[[") || out["answer"].(map[string]any)["a2ui"] != nil {
			t.Errorf("an older page must never see a card request: %v", out)
		}
	}
}

// Every component and function sent is in the catalog the page publishes. The production branch holds this service alone, so there is
// nothing to compare with there.
func TestEverythingSentIsInTheCatalog(t *testing.T) {
	raw, err := os.ReadFile("../../apps/website/public/a2ui/v1/catalog.json")
	if err != nil {
		t.Skip("the website is not in this checkout")
	}
	var catalog struct {
		CatalogID  string `json:"catalogId"`
		Components map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"components"`
		Functions map[string]any `json:"functions"`
	}
	if err := json.Unmarshal(raw, &catalog); err != nil || catalog.CatalogID != a2uiCatalog {
		t.Fatalf("catalog %q: %v", catalog.CatalogID, err)
	}
	surfaces := [][]obj{onePlan("solo", "monthly"), meeting("team", "monthly")}
	for _, who := range everyone {
		for _, name := range screenNames(who) {
			surfaces = append(surfaces, screens[name].draw(who, "yearly"))
		}
	}
	for _, surface := range surfaces {
		for _, c := range surface[0]["createSurface"].(obj)["components"].([]obj) {
			known, ok := catalog.Components[c["component"].(string)]
			if !ok {
				t.Errorf("%v is not in the catalog", c["component"])
			}
			for property := range c {
				if property != "id" && !strings.HasPrefix(property, "@") && known.Properties[property] == nil {
					t.Errorf("%v has no %q in the catalog", c["component"], property)
				}
			}
		}
	}
	raw, _ = json.Marshal(surfaces)
	for _, m := range regexp.MustCompile(`"@call":"(\w+)"`).FindAllSubmatch(raw, -1) {
		if name := string(m[1]); catalog.Functions[name] == nil {
			t.Errorf("%s is not in the catalog", name)
		}
	}
}

func TestEachPersonGetsOnlyTheirOwnScreens(t *testing.T) {
	for who, want := range map[string]int{"visitor": http.StatusBadRequest, "": http.StatusBadRequest, "root": http.StatusBadRequest, "member": http.StatusBadRequest, "lead": http.StatusOK, "owner": http.StatusOK} {
		s := newTestServer(t, map[string]string{})
		if code, _ := postAs(s, who, say("x"), obj{"name": "show", "context": obj{"what": "invite"}}); code != want {
			t.Errorf("%q asking for the invitation form got %d", who, code)
		}
	}
	s := newTestServer(t, map[string]string{})
	_, out := postAs(s, "member", say("I want to invite someone"), nil)
	if a := out["answer"].(map[string]any); a["a2ui"] != nil || !strings.Contains(a["reply"].(string), "Owners") {
		t.Errorf("someone who cannot invite is told who can: %v", a)
	}
	_, out = postAs(s, "lead", say("I want to invite someone"), nil)
	byID, _ := surfaceOf(t, out)
	if n := len(byID["role"]["options"].([]any)); n != 2 {
		t.Errorf("a team lead invites callers and closers, got %d roles", n)
	}
}

func TestEveryScreenHoldsTogetherAndNoneSendsAPrice(t *testing.T) {
	for _, who := range everyone {
		for _, name := range screenNames(who) {
			s := newTestServer(t, map[string]string{})
			code, out := postAs(s, who, say("x"), obj{"name": "show", "context": obj{"what": name}})
			if code != http.StatusOK {
				t.Fatalf("%s for %s: %d", name, who, code)
			}
			surfaceOf(t, out)
			if raw, _ := json.Marshal(out); pricePattern.Match(raw) {
				t.Errorf("%s for %s sends a price", name, who)
			}
		}
	}
}

// The page's own opening suggestions (apps/website/src/assistant-client.ts) and everyday ways to ask, answered without the AI.
func TestTheOpeningSuggestionsLeadToTheirScreen(t *testing.T) {
	for _, q := range []struct{ who, says, kind string }{
		{"visitor", "Which plan fits me?", "finder"}, {"visitor", "What can you show me?", "menu"}, {"visitor", "hi", "menu"}, {"visitor", "I want to sign in", "enter"},
		{"member", "Show my account", "account"}, {"member", "Search help", "help"}, {"member", "What can you show me?", "menu"},
		{"lead", "Show my team's activity", "activity"}, {"lead", "show my team activity", "activity"}, {"lead", "I want to invite someone", "invite"},
		{"owner", "Show my workspace", "workspace"}, {"owner", "how many seats do I have", "workspace"}, {"owner", "I want to write to support", "support"},
		{"staff", "Is everything working?", "status"}, {"owner", "How much does it cost?", "plans"}, {"owner", "what is a credit", "extras"}, {"visitor", "plans and prices", "plans"},
	} {
		s := newTestServer(t, map[string]string{})
		_, out := postAs(s, q.who, say(q.says), nil)
		list, _ := out["answer"].(map[string]any)["a2ui"].([]any)
		if len(list) == 0 {
			t.Errorf("%s saying %q got words alone: %v", q.who, q.says, out["answer"])
			continue
		}
		id := list[0].(map[string]any)["createSurface"].(map[string]any)["surfaceId"].(string)
		if !strings.HasPrefix(id, q.kind+"_") {
			t.Errorf("%s saying %q got %s, want %s", q.who, q.says, id, q.kind)
		}
	}
}

func TestAnotherQuestionCanFollowThePlanFinder(t *testing.T) {
	s := newTestServer(t, map[string]string{})
	_, first := postAs(s, "owner", say("Which plan fits me?"), nil)
	history := append(say("Which plan fits me?"), message{Role: "assistant", Content: replyOf(first)})
	for says, kind := range map[string]string{"my teams activity": "activity_", "just me": "plan_"} {
		_, out := postAs(s, "owner", append(history[:2:2], message{Role: "user", Content: says}), nil)
		if raw, _ := json.Marshal(out); !strings.Contains(string(raw), `"surfaceId":"`+kind) {
			t.Errorf("%q after the finder got %s", says, raw)
		}
	}
}
