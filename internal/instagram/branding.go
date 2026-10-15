package instagram

import "github.com/cloud-in-a-bottle/bottled-bridge-core/web"

var Branding = web.Branding{
	Title:       "Bottled Instagram",
	Network:     "Instagram",
	AccentColor: "#d6246e",
	LoginIntro: "This server logs in to your Instagram account like another browser would, and keeps a copy of your " +
		"direct messages. Instagram is quick to challenge or lock accounts it thinks are automated; this app keeps " +
		"its requests to about what the Instagram website makes, but there's some risk all the same. Logging in with " +
		"cookies from a browser where you're already signed in is the least likely to be challenged.",
	LoginFlows: []web.LoginFlowLabel{
		{ID: "instagram", Label: "Cookies from instagram.com",
			Hint: "Recommended. Copy your session from a browser where you're logged in to instagram.com."},
		{ID: "instagram-password", Label: "Username and password",
			Hint: "Logs in the way the Instagram app does. You may be asked for a 2FA code."},
	},
	LoginFallbackHint: "Try logging in with cookies instead.",
	HistoryHelp: "Each chat brings its last ~10 messages when it first appears here, and anything missed while this " +
		"server was offline. Older messages are fetched from Instagram when you ask, 20 at a time, with the button " +
		"at the top of the chat: nothing is fetched in the background, to keep this server's traffic like a normal " +
		"client's.",
	OnDemandHistory: true,
}
