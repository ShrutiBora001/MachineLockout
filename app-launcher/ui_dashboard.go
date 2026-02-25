package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func makeDashboardView(win fyne.Window, sess Session, embeddedGatekeeper []byte) fyne.CanvasObject {
	// Top bar: title on the left, username on the right.
	appTitle := canvas.NewText("TANDON Maker Space - NYU", color.NRGBA{R: 250, G: 251, B: 255, A: 255})
	appTitle.TextStyle = fyne.TextStyle{Bold: true}
	appTitle.TextSize = 18

	userText := canvas.NewText(sess.Username, color.NRGBA{R: 230, G: 236, B: 250, A: 255})
	userText.TextStyle = fyne.TextStyle{Bold: true}
	userText.TextSize = 14

	var rightControls fyne.CanvasObject
	if sess.Role == "admin" {
		addAppBtn := widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
			promptAddExtraApp(win)
		})
		changePathBtn := widget.NewButtonWithIcon("", theme.FolderOpenIcon(), func() {
			askForBambooExePath(win, func(p string) {
				if err := saveBambooExePath(p); err != nil {
					dialog.ShowError(err, win)
				}
			})
		})
		rightControls = container.NewHBox(changePathBtn, addAppBtn, layout.NewSpacer(), userText)
	} else {
		rightControls = container.NewHBox(layout.NewSpacer(), userText)
	}

	leftHeader := container.NewHBox(appTitle)

	topBarRow := container.NewBorder(nil, nil, leftHeader, rightControls, layout.NewSpacer())
	topBar := glassPanel(container.NewPadded(topBarRow))

	// Hero tile: huge Bambu tile.
	bambuTitle := canvas.NewText("Bambu Studio", color.NRGBA{R: 250, G: 251, B: 255, A: 255})
	bambuTitle.TextStyle = fyne.TextStyle{Bold: true}
	bambuTitle.TextSize = 34

	bambuDesc := canvas.NewText(
		"Launch Bambu from here. The gatekeeper blocks direct starts unless opened from this dashboard.",
		color.NRGBA{R: 206, G: 214, B: 232, A: 255},
	)
	bambuDesc.TextSize = 15

	launchBtn := widget.NewButtonWithIcon("Launch", theme.MediaPlayIcon(), func() {
		doLaunch := func(appExe string) {
			if err := ensureGatekeeperInstalledAt(appExe, embeddedGatekeeper); err != nil {
				dialog.ShowError(err, win)
				return
			}
			if err := launchFromDashboard(appExe); err != nil {
				dialog.ShowError(err, win)
				return
			}
		}

		if p, err := readSavedBambooExePath(); err == nil {
			doLaunch(p)
			return
		}

		askForBambooExePath(win, func(p string) {
			if err := saveBambooExePath(p); err != nil {
				dialog.ShowError(err, win)
				return
			}
			doLaunch(p)
		})
	})
	launchBtn.Importance = widget.HighImportance

	heroInner := container.NewBorder(
		container.NewVBox(bambuTitle, bambuDesc),
		nil,
		nil,
		launchBtn,
		layout.NewSpacer(),
	)
	hero := neuGlassCard(container.NewPadded(heroInner), fyne.NewSize(0, 640))

	// Extra apps section (below Bambu).
	extraApps, _ := loadExtraApps()
	var appsSection fyne.CanvasObject = layout.NewSpacer()
	if len(extraApps) > 0 {
		sectionTitle := canvas.NewText("Apps", color.NRGBA{R: 230, G: 236, B: 250, A: 255})
		sectionTitle.TextStyle = fyne.TextStyle{Bold: true}
		sectionTitle.TextSize = 16

		var cards []fyne.CanvasObject
		for _, app := range extraApps {
			name := app.Name
			path := app.Path

			t := canvas.NewText(name, color.NRGBA{R: 245, G: 246, B: 250, A: 255})
			t.TextStyle = fyne.TextStyle{Bold: true}
			t.TextSize = 14

			btn := widget.NewButtonWithIcon("Launch", theme.MediaPlayIcon(), func() {
				if err := launchFromDashboard(path); err != nil {
					dialog.ShowError(err, win)
				}
			})
			btn.Importance = widget.MediumImportance

			cardInner := container.NewBorder(
				container.NewVBox(t),
				nil,
				nil,
				btn,
				layout.NewSpacer(),
			)
			card := neuGlassCard(container.NewPadded(cardInner), fyne.NewSize(0, 160))
			cards = append(cards, card)
		}

		cols := 2
		if len(cards) == 1 {
			cols = 1
		} else if len(cards) > 4 {
			cols = 3
		}
		grid := container.New(layout.NewGridLayoutWithColumns(cols), cards...)
		appsSection = container.NewPadded(container.NewVBox(sectionTitle, grid))
	}

	// Admin watermark
	var watermark fyne.CanvasObject = layout.NewSpacer()
	if sess.Role == "admin" {
		wm := canvas.NewText("ADMIN", color.NRGBA{R: 255, G: 255, B: 255, A: 20})
		wm.TextStyle = fyne.TextStyle{Bold: true}
		wm.TextSize = 140
		wm.Alignment = fyne.TextAlignCenter
		watermark = container.NewCenter(wm)
	}

	body := container.NewVBox(
		topBar,
		layout.NewSpacer(),
		hero,
	)

	if len(extraApps) > 0 {
		body.Add(layout.NewSpacer())
		body.Add(appsSection)
	}

	return container.NewMax(
		watermark,
		container.NewPadded(body),
	)
}

// promptAddExtraApp asks admin for a name and exe path and appends it to apps.json.
func promptAddExtraApp(win fyne.Window) {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("App name (e.g. PrusaSlicer)")

	pathText := canvas.NewText("No file selected", color.NRGBA{R: 200, G: 208, B: 226, A: 255})
	pathText.TextSize = 11

	var selectedPath string

	chooseBtn := widget.NewButtonWithIcon("Choose .exe", theme.FileApplicationIcon(), func() {
		fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			p := normalizeFyneURIPath(rc.URI().Path())
			_ = rc.Close()
			selectedPath = p
			pathText.Text = p
			pathText.Refresh()
		}, win)
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".exe"}))
		fd.SetConfirmText("Use this app")
		fd.Show()
	})

	form := widget.NewForm(
		widget.NewFormItem("Name", nameEntry),
	)

	content := container.NewVBox(
		form,
		chooseBtn,
		pathText,
	)

	dialog.NewCustomConfirm("Add Application", "Save", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		if nameEntry.Text == "" || selectedPath == "" {
			dialog.ShowError(fyne.NewError("missing data", "Please enter a name and choose an executable."), win)
			return
		}

		apps, err := loadExtraApps()
		if err != nil {
			dialog.ShowError(err, win)
			return
		}

		apps = append(apps, ExtraApp{Name: nameEntry.Text, Path: selectedPath})
		if err := saveExtraApps(apps); err != nil {
			dialog.ShowError(err, win)
			return
		}

		dialog.ShowInformation("App added", "Restart the launcher to see the new app tile.", win)
	}, win).Show()
}

