package main

// The screens the chat can show, and for whom. A screen is sent whole; the page shows more of it as the chat gets bigger (showFrom,
// showUntil and Grid), so making the chat bigger needs no new answer. For a signed-in person this service learns only what kind of
// person is looking: names, plans and numbers are read by the page itself, as that person, and never pass through here. A screen that
// would change something fills in the dashboard's own form; the person presses the button there.

import (
	"slices"
	"strings"
)

// The kinds of people. The page says which; it only chooses screens, so claiming another kind shows forms that person's own sign-in
// is then refused on.
var (
	everyone = []string{"visitor", "member", "lead", "owner", "staff"}
	signedIn = []string{"member", "lead", "owner", "staff"}
	runsTeam = []string{"lead", "owner"}
)

func (r *a2uiRequest) who() string {
	if slices.Contains(everyone, r.Audience) {
		return r.Audience
	}
	return "visitor"
}

type screen struct {
	for_  []string
	about string // for the AI: when to show it
	reply string // what the chat says when a button opens it
	draw  func(audience, pay string) []obj
}

func (s screen) allowed(audience string) bool { return slices.Contains(s.for_, audience) }

var screens map[string]screen

func init() { // filled here because the menu screen lists the others
	screens = map[string]screen{
		"menu":      {everyone, "everything you can show; for greetings and \"what can you do\"", "Here is what I can show you.", menu},
		"finder":    {everyone, "a short form that finds the right plan", "Two quick questions and I will show you the plan that fits.", func(_, _ string) []obj { return finder() }},
		"plans":     {everyone, "the plans with their prices; for any question about price or plans", "Here are the plans you can start now. Every feature is in each of them.", func(_, pay string) []obj { return allPlans(pay) }},
		"extras":    {everyone, "what a credit buys and what extras cost", "Calling never uses credits. This is what does, and what extras cost.", extras},
		"features":  {everyone, "the features and how ready each one is", "These are the features, and how far along each one is.", features},
		"help":      {everyone, "a search of the help articles; for how-to questions", "Search the help articles here.", help},
		"status":    {everyone, "whether each part of Caller Whale is working right now", "This is how each part of Caller Whale is doing right now.", status},
		"enter":     {[]string{"visitor"}, "sign in, create an account or reset a password", "Pick one and I will open it.", enter},
		"account":   {signedIn, "the person's own account, role and dashboard sections", "This is your account, and where everything is.", account},
		"settings":  {signedIn, "security, privacy, access and connection settings", "Which settings do you want to open?", settings},
		"workspace": {runsTeam, "their workspace's plan, seats and people", "This is your workspace right now.", workspace},
		"activity":  {runsTeam, "calls, results and tasks for each person on their team", "This is what your team did.", activity},
		"invite":    {runsTeam, "a form that invites someone to their workspace", "Who are you inviting? I will fill in the invitation on your dashboard for you to check and send.", invite},
		"support":   {[]string{"owner"}, "a form that writes to Caller Whale's support", "Tell me what is wrong. I will fill it in on your dashboard for you to check and send.", support},
	}
}

func screenNames(audience string) []string {
	names := []string{}
	for name, s := range screens {
		if s.allowed(audience) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// audienceFacts tells the AI a little more about a signed-in person's side of the site.
var audienceFacts = map[string]string{
	"member": "\n- The visitor is signed in and belongs to a workspace or has only an account. You cannot see their details: show a screen instead of guessing.",
	"lead":   "\n- The visitor is signed in and leads a team: their dashboard has Overview, Your team, Invitations, Activity and Settings. You cannot see their details: show a screen instead of guessing.",
	"owner":  "\n- The visitor is signed in and runs a workspace: their dashboard has Overview, Teams and members, Invitations, Activity, Support and Settings. You cannot see their details: show a screen instead of guessing.",
	"staff":  "\n- The visitor is signed in and works for Caller Whale, on the staff dashboard. You cannot see any customer's details.",
}

// memberTopics are asked only by signed-in people, and are tried before everyone's topics.
var memberTopics = []topic{
	{"invite", []string{"invite", "invite someone", "invitation", "invitations", "add someone", "add a person", "add a caller", "new member"},
		answer{Reply: "Owners, admins and team leads invite people from Dashboard → Invitations.", show: "invite"}},
	{"activity", []string{"activity", "team activity", "my team activity", "teams activity", "my team's activity", "what did my team do", "how many calls", "my team's numbers", "team report", "performance", "calls today"},
		answer{Reply: "Owners and team leads see what everyone did under Dashboard → Activity.", show: "activity"}},
	{"workspace", []string{"my workspace", "my plan", "our plan", "seats", "how many seats", "my team", "who is in my team"},
		answer{Reply: "Your workspace's plan and people are on your dashboard.", show: "workspace"}},
	{"settings", []string{"settings", "my settings", "two-step", "2fa", "privacy", "my devices", "connections", "change my password"},
		answer{Reply: "Which settings do you want to open?", show: "settings"}},
	{"support", []string{"support", "write to support", "contact support", "report a problem", "something is broken"},
		answer{Reply: "Owners and admins can write to us from Dashboard → Support. Anyone can use the contact page.", Link: &link{"Contact the team", "/contact"}, show: "support"}},
	{"account", []string{"my account", "my dashboard", "dashboard", "my role", "where is"},
		answer{Reply: "This is your account, and where everything is.", show: "account"}},
}

var menuTopics = []topic{
	{"menu", []string{"what can you show me", "what can you do", "what can i do here", "menu", "hello", "hi", "hey", "options"}, answer{Reply: "Here is what I can show you.", show: "menu"}},
	{"plans", []string{"plans and prices", "show me the plans", "all the plans", "compare plans", "compare the plans", "pricing"}, answer{Reply: "Here are the plans you can start now. Every feature is in each of them.", show: "plans"}},
	{"features", []string{"features", "what features", "show me the features"}, answer{Reply: "These are the features, and how far along each one is.", show: "features"}},
	{"status", []string{"status", "is everything working", "is it down", "outage", "not working"}, answer{Reply: "This is how each part of Caller Whale is doing right now.", show: "status"}},
	{"extras", []string{"credits", "credit", "extras", "extra texts", "extra number", "what is a credit"}, answer{Reply: "Calling never uses credits. This is what does, and what extras cost.", show: "extras"}},
	{"help", []string{"help", "search help", "how do i", "help articles"}, answer{Reply: "Search the help articles here.", show: "help"}},
	{"enter", []string{"sign in", "signin", "log in", "login"}, answer{Reply: "Pick one and I will open it.", show: "enter"}},
}

// scriptedFor answers from what is written down. A page that can draw screens (audience is not empty) also gets the questions whose
// answer is a screen.
func scriptedFor(history []message, audience string) (answer, bool) {
	last := history[len(history)-1].Content
	if audience == "" || len(tokenPattern.FindAllString(last, -1)) > 9 {
		return scripted(history)
	}
	if askedTeamSize(history) {
		if _, ok := advise(last); ok {
			return scripted(history)
		}
	}
	lists := [][]topic{menuTopics}
	if audience != "visitor" {
		lists = [][]topic{memberTopics, menuTopics}
	}
	best, score := topic{}, 0
	for _, list := range lists {
		if t, n := matchIn(list, last); n > score {
			best, score = t, n
		}
	}
	if _, n := match(last); score > 0 && score >= n {
		if best.id == "enter" && audience != "visitor" {
			return answer{Reply: "You are signed in already.", show: "account"}, true
		}
		if shown := screens[best.ans.show]; shown.allowed(audience) { // otherwise the words say who can
			best.ans.Reply = shown.reply
		}
		return best.ans, true
	}
	return scripted(history)
}

func askedTeamSize(history []message) bool {
	return len(history) >= 2 && history[len(history)-2].Role == "assistant" && strings.Contains(history[len(history)-2].Content, askTeamSize)
}

// More pieces (the first ones are in a2ui.go).

// from shows a component only once the chat is this big ("medium" or "large"); until hides it once the chat is bigger than this.
func from(size string, c obj) obj { c["showFrom"] = size; return c }
func until(size string, c []obj) []obj {
	c[0]["showUntil"] = size
	return c
}

// grid puts its children in as many columns as fit, each at least this many pixels wide.
func grid(id string, width int, children ...string) obj {
	return obj{"id": id, "component": "Grid", "minColumn": width, "children": children}
}

// run is a button for something the page does itself.
func run(id, label, variant, function string, args obj) []obj {
	return []obj{
		{"id": id, "component": "Button", "child": id + "_label", "variant": variant, "action": obj{"functionCall": obj{"@call": function, "args": args}}},
		text(id+"_label", label),
	}
}

func show(id, label, what, said string) []obj {
	return button(id, label, "default", "show", said, obj{"what": what})
}

func open(id, label, page string) []obj {
	return run(id, label, "default", "openPage", obj{"page": page})
}

func section(id, label, variant, name string) []obj {
	return run(id, label, variant, "openDashboard", obj{"section": name})
}

func field(id, label, at, placeholder, variant string) obj {
	return obj{"id": id, "component": "TextField", "label": label, "value": path(at), "placeholder": placeholder, "variant": variant}
}

func card(child string) obj { return obj{"id": "root", "component": "Card", "child": child} }

func menu(audience, _ string) []obj {
	items := [][]obj{}
	add := func(label, what, said string) { items = append(items, show("item_"+what, label, what, said)) }
	if audience != "visitor" {
		add("My account", "account", "Show my account")
	}
	if slices.Contains(runsTeam, audience) {
		add("My workspace", "workspace", "Show my workspace")
		add("Team activity", "activity", "Show my team's activity")
		add("Invite someone", "invite", "I want to invite someone")
	}
	if audience == "owner" {
		add("Write to support", "support", "I want to write to support")
	}
	if audience != "visitor" {
		add("Settings", "settings", "Open my settings")
	} else {
		add("Find my plan", "finder", "Which plan fits me?")
		add("Plans and prices", "plans", "Show me the plans")
	}
	add("Features", "features", "Show me the features")
	add("Credits and extras", "extras", "What do credits and extras cost?")
	add("Search help", "help", "I want to search help")
	add("Is everything working?", "status", "Is everything working?")
	if audience == "visitor" {
		add("Sign in or join", "enter", "I want to sign in or join")
	}
	ids := []string{}
	for _, item := range items {
		ids = append(ids, item[0]["id"].(string))
	}
	return create("menu", obj{}, append(items, []obj{grid("root", 150, ids...)})...)
}

func extras(_, _ string) []obj {
	return create("extras", obj{}, []obj{
		column("root", "tabs", "both", "plans"),
		{"id": "tabs", "component": "Tabs", "showUntil": "small", "tabs": []obj{{"title": "What a credit buys", "child": "credits"}, {"title": "Extras", "child": "extras"}}},
		{"id": "credits", "component": "PriceList", "what": "credits"}, {"id": "extras", "component": "PriceList", "what": "extras"},
		from("medium", grid("both", 240, "credits_beside", "extras_beside")),
		{"id": "credits_beside", "component": "PriceList", "what": "credits"}, {"id": "extras_beside", "component": "PriceList", "what": "extras"},
	}, button("plans", "See the plans", "default", "show", "Show me the plans", obj{"what": "plans"}))
}

func features(_, _ string) []obj {
	return create("features", obj{}, []obj{column("root", "list", "go"), {"id": "list", "component": "FeatureList"}}, show("go", "See the plans", "plans", "Show me the plans"))
}

func help(_, _ string) []obj {
	return create("help", obj{"query": ""}, []obj{card("body"), column("body", "query", "found", "ask"),
		field("query", "Search help", "/query", "Try: import, texting, files", "shortText"),
		{"id": "found", "component": "HelpResults", "query": path("/query")}}, run("ask", "Ask the team instead", "borderless", "openPage", obj{"page": "/contact"}))
}

func status(_, _ string) []obj {
	return create("status", obj{}, []obj{card("body"), column("body", "list", "more"), {"id": "list", "component": "StatusList"}}, run("more", "Open the status page", "borderless", "openPage", obj{"page": "/status"}))
}

func enter(_, _ string) []obj {
	return create("enter", obj{}, []obj{grid("root", 160, "join", "signin", "forgot")},
		run("join", "Create an account", "primary", "openPage", obj{"page": "/signup"}), open("signin", "Sign in", "/signin"), open("forgot", "Reset my password", "/forgot"))
}

func account(audience, _ string) []obj {
	return create("account", obj{}, []obj{column("root", "me", "places", "settings"), {"id": "me", "component": "AccountCard"}, {"id": "places", "component": "DashboardMenu"}},
		show("settings", "Settings", "settings", "Open my settings"))
}

func settings(_, _ string) []obj {
	parts, ids := [][]obj{}, []string{}
	for _, tab := range [][2]string{{"security", "Security and two-step"}, {"privacy", "Privacy"}, {"access", "My access"}, {"connections", "Connections"}} {
		ids = append(ids, tab[0])
		parts = append(parts, run(tab[0], tab[1], "default", "openSettings", obj{"tab": tab[0]}))
	}
	return create("settings", obj{}, append(parts, []obj{grid("root", 160, ids...)})...)
}

func workspace(audience, _ string) []obj {
	return create("workspace", obj{"days": []string{"7"}}, []obj{
		column("root", "space", "week", "actions"), {"id": "space", "component": "WorkspaceCard"},
		from("large", obj{"id": "week", "component": "ActivityTable", "days": path("/days/0")}),
		grid("actions", 150, "people", "invite", "activity"),
	}, section("people", "Open the team", "primary", "team"), show("invite", "Invite someone", "invite", "I want to invite someone"), show("activity", "Team activity", "activity", "Show my team's activity"))
}

func activity(_, _ string) []obj {
	return create("activity", obj{"days": []string{"7"}}, []obj{
		column("root", "days", "table", "bigger", "open"), choice("days", "Over", "/days", option{"Today", "1"}, option{"7 days", "7"}, option{"30 days", "30"}),
		{"id": "table", "component": "ActivityTable", "days": path("/days/0")},
	}, until("small", run("bigger", "Show every column", "default", "resizeChat", obj{"to": "full"})),
		run("open", "Open it on the dashboard", "primary", "openDashboard", obj{"section": "activity", "days": path("/days/0")}))
}

func invite(audience, _ string) []obj {
	roles := []option{{"Caller", "caller"}, {"Closer", "closer"}}
	if audience == "owner" {
		roles = append(roles, option{"Team lead", "manager"}, option{"Client", "client"})
	}
	return create("invite", obj{"email": "", "role": []string{"caller"}}, []obj{card("form"), column("form", "email", "role", "go"),
		field("email", "Their email", "/email", "name@company.com", "shortText"), choice("role", "Their role", "/role", roles...)},
		mustFill(run("go", "Fill in the invitation", "primary", "fillInvitation", obj{"email": path("/email"), "role": path("/role/0")}), "/email", "Enter their email first."))
}

func support(_, _ string) []obj {
	return create("support", obj{"subject": "", "message": ""}, []obj{card("form"), column("form", "subject", "message", "go", "help"),
		field("subject", "What is it about?", "/subject", "Texting stopped", "shortText"), field("message", "What happened?", "/message", "What you did, and what you saw", "longText")},
		mustFill(run("go", "Fill in the message", "primary", "fillSupport", obj{"subject": path("/subject"), "message": path("/message")}), "/message", "Say what happened first."),
		button("help", "Search help first", "borderless", "show", "I want to search help", obj{"what": "help"}))
}
