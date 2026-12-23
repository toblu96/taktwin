package simapp

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// The theme's ground in the dark and in the light look, which a window shows while its page loads
// and at its edges while it is made larger.
var (
	groundDark  = application.NewRGB(11, 12, 13)
	groundLight = application.NewRGB(244, 245, 247)
)

// ground is the one of the look the app has now.
func ground(app *application.App) application.RGBA {
	switch (SettingsService{}).Look() {
	case LookDark:
		return groundDark
	case LookLight:
		return groundLight
	}
	if app == nil || app.Env.IsDarkMode() {
		return groundDark
	}
	return groundLight
}

func paintWindows(app *application.App) {
	colour := ground(app)
	for _, w := range app.Window.GetAll() {
		w.SetBackgroundColour(colour)
	}
}

// FollowLook keeps the windows' ground in the app's look. The system's look is only known once the
// app runs, and can change while it does.
func FollowLook(app *application.App) {
	paint := func(*application.ApplicationEvent) { paintWindows(app) }
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, paint)
	app.Event.OnApplicationEvent(events.Common.ThemeChanged, paint)
}

// Window gives a window of the app its look: no title bar of the system, as the page draws its
// own (TitleBar.vue in the frontend), and the ground of the page while that loads. A Mac keeps
// its three buttons, which a compact toolbar puts in the middle of the page's bar. Windows has
// no frame but its edge and shadow, so the page draws the buttons there (WindowFrame.vue), and
// WebView2 takes its bar for a title bar, to drag, to double-click and with the system's menu.
// Elsewhere the window keeps the system's title bar.
func Window(o application.WebviewWindowOptions) application.WebviewWindowOptions {
	o.BackgroundColour = ground(application.Get())
	switch runtime.GOOS {
	case "darwin":
		o.Mac.TitleBar = application.MacTitleBarHiddenInset
		o.Mac.TitleBar.ToolbarStyle = application.MacToolbarStyleUnifiedCompact
	case "windows":
		o.Frameless = true
		o.Windows.NonClientRegionSupport = true
	}
	return o
}
