package main

// A2UI (https://a2ui.org/specification/v1.0-a2ui/): an answer can carry a small piece of interface beside its words. This service sends
// "createSurface" messages made of the components in the website's own catalog (apps/website/public/a2ui/v1/catalog.json); the page
// draws them in its own style. Only a page that says it knows the catalog gets one. Every surface is written here: the AI may pick one
// by name (cardPattern) but never writes one, so it cannot invent a plan, a price or a form. No price is sent either: a PlanCard names
// a plan, and the page fills in its price from the same list the pricing page uses.

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"slices"
	"strings"
)

const (
	a2uiVersion = "1.0"
	a2uiCatalog = "https://callerwhale.com/a2ui/v1/catalog.json"
)

type obj = map[string]any

// a2uiRequest is what the page adds to a chat message: what it can draw, who is looking (audiences in screens.go: a kind of person,
// never which person), and the button that was pressed, if one was.
type a2uiRequest struct {
	Audience     string `json:"audience"`
	Capabilities map[string]struct {
		SupportedCatalogIDs []string `json:"supportedCatalogIds"`
	} `json:"capabilities"`
	Message *struct {
		Version string      `json:"version"`
		Action  *a2uiAction `json:"action"`
	} `json:"message"`
}

type a2uiAction struct {
	Name    string `json:"name"`
	Context obj    `json:"context"`
}

func (r *a2uiRequest) supported() bool {
	return r != nil && slices.Contains(r.Capabilities[a2uiVersion].SupportedCatalogIDs, a2uiCatalog)
}

// text reads one value from an action's context. A choice arrives as a list of what was picked.
func (a *a2uiAction) text(name string) string {
	switch v := a.Context[name].(type) {
	case string:
		return v
	case []any:
		if len(v) == 1 {
			s, _ := v[0].(string)
			return s
		}
	}
	return ""
}

// onAction answers a pressed button. ok is false for anything this service never offered.
func onAction(a *a2uiAction, audience string) (answer, bool) {
	pay := a.text("pay")
	if pay != "yearly" {
		pay = "monthly"
	}
	switch a.Name {
	case "find_plan":
		if found, ok := advise(a.text("people")); ok && found.plan != "" {
			found.pay = pay
			return found, true
		}
	case "show":
		if s, ok := screens[a.text("what")]; ok && s.allowed(audience) {
			return answer{Reply: s.reply, show: a.text("what"), pay: pay}, true
		}
	case "arrange_meeting":
		if plan := a.text("plan"); openPlan(plan) {
			return answer{Reply: "Good choice. Tell me when suits you, and I will put it in the contact form for you to check and send.", show: "meeting", plan: plan, pay: pay}, true
		}
	}
	return answer{}, false
}

func openPlan(id string) bool { return id == "solo" || id == "duo" || id == "team" }

// cardPattern is how the AI asks for a surface: a line of its own such as [[card:plans]].
var cardPattern = regexp.MustCompile(`\[\[card:([a-z_]{1,20})\]\]`)

// cardRules tells the AI which screens it may show this person.
func cardRules(audience string) string {
	rules := "\n- If one of these screens answers the visitor better than words, end your reply with its tag on its own line and nothing after it. Use at most one, and never mention the tags:"
	for _, name := range screenNames(audience) {
		rules += "\n  [[card:" + name + "]] " + screens[name].about
	}
	return rules
}

// takeCard removes the AI's card request from its reply and says which surface it named, if it is one that may be shown.
func takeCard(reply, audience string) (string, string) {
	show := ""
	if m := cardPattern.FindStringSubmatch(reply); m != nil && screens[m[1]].allowed(audience) {
		show = m[1]
	}
	return strings.TrimSpace(cardPattern.ReplaceAllString(reply, "")), show
}

// withSurface adds the surface an answer names. The buttons on it replace the suggestions and the link that led to the same place.
func withSurface(a answer, audience string) answer {
	pay := a.pay
	if pay == "" {
		pay = "monthly"
	}
	s := screens[a.show]
	switch {
	case a.show == "plan":
		a.A2UI = onePlan(a.plan, pay)
	case a.show == "meeting":
		a.A2UI = meeting(a.plan, pay)
	case s.allowed(audience):
		a.A2UI = s.draw(audience, pay)
	default:
		return a
	}
	a.Suggestions, a.Link = nil, nil
	return a
}

// The pieces surfaces are made of.

func path(p string) obj         { return obj{"@path": p} }
func text(id, words string) obj { return obj{"id": id, "component": "Text", "text": words} }
func column(id string, c ...string) obj {
	return obj{"id": id, "component": "Column", "children": c}
}
func planCard(id, plan string) obj {
	return obj{"id": id, "component": "PlanCard", "plan": plan, "pay": path("/pay/0")}
}

type option struct{ label, value string }

func choice(id, label, at string, options ...option) obj {
	list := make([]obj, len(options))
	for i, o := range options {
		list[i] = obj{"label": o.label, "value": o.value}
	}
	return obj{"id": id, "component": "ChoicePicker", "label": label, "variant": "mutuallyExclusive", "displayStyle": "chips", "options": list, "value": path(at)}
}

func howToPay() obj {
	return choice("pay", "How you pay", "/pay", option{"Monthly", "monthly"}, option{"Yearly, costs less", "yearly"})
}

// button is a Button and the Text inside it. Its event says what was pressed, and userMessage is what the chat shows the person said.
func button(id, label, variant, event, said string, context obj) []obj {
	return []obj{
		{"id": id, "component": "Button", "child": id + "_label", "variant": variant,
			"action": obj{"event": obj{"name": event, "userMessage": said, "context": context}}},
		text(id+"_label", label),
	}
}

func mustFill(b []obj, at, message string) []obj {
	b[0]["@checks"] = []obj{{"condition": obj{"@call": "required", "args": obj{"value": path(at)}}, "message": message}}
	return b
}

// create is the one message that draws a surface. Its id is new each time: two of the same kind can be in one conversation.
func create(kind string, data obj, components ...[]obj) []obj {
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	return []obj{{"version": a2uiVersion, "createSurface": obj{
		"surfaceId": kind + "_" + hex.EncodeToString(id), "catalogId": a2uiCatalog, "components": slices.Concat(components...), "dataModel": data,
	}}}
}

func finder() []obj {
	return create("finder", obj{"people": []string{}, "pay": []string{"monthly"}},
		[]obj{
			{"id": "root", "component": "Card", "child": "form"},
			column("form", "people", "pay", "find"),
			choice("people", "People making calls", "/people", option{"Just me", "1"}, option{"Two of us", "2"}, option{"3 to 10", "3"}, option{"More than 10", "11"}),
			howToPay(),
		},
		mustFill(button("find", "Show my plan", "primary", "find_plan", "Show me the plan that fits", obj{"people": path("/people"), "pay": path("/pay")}), "/people", "Pick how many people will call."))
}

func planName(id string) string { return strings.ToUpper(id[:1]) + id[1:] }

func startButton(plan string) []obj {
	return button("start_"+plan, "Arrange a meeting", "primary", "arrange_meeting", "I would like the "+planName(plan)+" plan", obj{"plan": plan, "pay": path("/pay")})
}

func onePlan(plan, pay string) []obj {
	return create("plan", obj{"pay": []string{pay}},
		[]obj{{"id": "root", "component": "Card", "child": "body"}, column("body", "card", "pay", "start_"+plan, "others"), planCard("card", plan), howToPay()},
		startButton(plan),
		button("others", "See the other plans", "borderless", "show", "Show me all the plans", obj{"what": "plans", "pay": path("/pay")}))
}

func allPlans(pay string) []obj {
	parts, cards := [][]obj{{howToPay()}}, []string{}
	for _, plan := range []string{"solo", "duo", "team"} {
		cards = append(cards, "box_"+plan)
		parts = append(parts, []obj{{"id": "box_" + plan, "component": "Card", "child": "body_" + plan}, column("body_"+plan, "card_"+plan, "start_"+plan), planCard("card_"+plan, plan)}, startButton(plan))
	}
	return create("plans", obj{"pay": []string{pay}}, append(parts,
		[]obj{
			column("root", "pay", "cards", "bigger", "more", "table", "extras"),
			grid("cards", 200, cards...),
			from("medium", obj{"id": "table", "component": "PlanTable", "pay": path("/pay/0")}),
			from("large", obj{"id": "extras", "component": "PriceList", "what": "extras"}),
		},
		until("small", run("bigger", "Compare them side by side", "default", "resizeChat", obj{"to": "full"})),
		until("medium", button("more", "What credits and extras cost", "borderless", "show", "What do credits and extras cost?", obj{"what": "extras"})))...)
}

// meeting asks when, and hands the words to the contact form inside the page (openMeetingRequest): they are never sent here.
func meeting(plan, pay string) []obj {
	fields := []string{"card", "when", "go"}
	components := []obj{
		{"id": "root", "component": "Card", "child": "form"},
		{"id": "card", "component": "PlanCard", "plan": plan, "pay": pay, "compact": true},
		{"id": "when", "component": "TextField", "label": "Days and times that suit you", "placeholder": "Tuesday or Thursday, after 2 pm", "value": path("/when")},
		{"id": "go", "component": "Button", "child": "go_label", "variant": "primary", "action": obj{"functionCall": obj{"@call": "openMeetingRequest",
			"args": obj{"plan": plan, "pay": pay, "when": path("/when"), "people": path("/people")}}}},
		text("go_label", "Continue to the contact form"),
	}
	if plan == "team" {
		fields = slices.Insert(fields, 1, "people")
		components = append(components, obj{"id": "people", "component": "TextField", "label": "How many people you are", "variant": "number", "placeholder": "5", "value": path("/people")})
	}
	return create("meeting", obj{"when": "", "people": ""}, append(components, column("form", fields...)))
}
