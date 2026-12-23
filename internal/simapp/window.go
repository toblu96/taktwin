package simapp

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Window gives a window of the app its look: no title bar of the system, as the page draws its
// own (TitleBar.vue in the frontend), and the ground of the page while that loads. A Mac keeps
// its three buttons, which a compact toolbar puts in the middle of the page's bar. Windows has
// no frame but its edge and shadow, so the page draws the buttons there (WindowFrame.vue), and
// WebView2 takes its bar for a title bar, to drag, to double-click and with the system's menu.
// Elsewhere the window keeps the system's title bar.
func Window(o application.WebviewWindowOptions) application.WebviewWindowOptions {
	o.BackgroundColour = application.NewRGB(11, 12, 13)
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
