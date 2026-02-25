package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// BambuGate.exe must exist next to this file at build time.
//go:embed BambuGate.exe
var embeddedGatekeeper []byte

func main() {
	_ = startAuthService()

	a := app.NewWithID("com.example.applauncher")
	a.Settings().SetTheme(theme.DarkTheme())

	w := a.NewWindow("Machine Launcher")
	w.Resize(fyne.NewSize(1400, 860))

	// Midnight Noir background (gradient-style)
	bg := newMidnightGradient()

	// Root content switches from login -> dashboard.
	var setRoot func(fyne.CanvasObject)
	setRoot = func(main fyne.CanvasObject) {
		w.SetContent(container.NewMax(
			bg,
			container.NewBorder(
				nil, nil, nil, nil,
				container.NewPadded(main),
			),
		))
	}

	loginView := makeLoginView(w, func(sess Session) {
		dash := makeDashboardView(w, sess, embeddedGatekeeper)
		setRoot(dash)
	})
	setRoot(loginView)

	w.CenterOnScreen()
	w.ShowAndRun()

	// When the launcher closes, also close any running Bambu app instance.
	stopBambuIfRunning()
}
