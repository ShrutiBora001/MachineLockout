package main

import (
	"context"
	"errors"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func makeLoginView(win fyne.Window, onSuccess func(Session)) fyne.CanvasObject {
	title := canvas.NewText("TANDON Maker Space - NYU", color.NRGBA{R: 250, G: 251, B: 255, A: 255})
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 26

	subtitle := canvas.NewText("Sign in (mock accounts: admin, usera, userb)", color.NRGBA{R: 206, G: 214, B: 232, A: 255})
	subtitle.TextSize = 13

	username := widget.NewSelect([]string{"admin", "usera", "userb"}, func(string) {})
	username.PlaceHolder = "Choose user"

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Admin password: TandonMakes")

	status := canvas.NewText("", color.NRGBA{R: 230, G: 236, B: 250, A: 255})
	status.TextSize = 12

	loginBtn := widget.NewButtonWithIcon("Login", theme.ConfirmIcon(), func() {
		u := username.Selected
		if u == "" {
			dialog.ShowError(errors.New("select a username"), win)
			return
		}

		status.Text = "Authenticating…"
		status.Refresh()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		sess, err := loginAndVerify(ctx, u, password.Text)
		if err != nil {
			status.Text = ""
			status.Refresh()
			dialog.ShowError(err, win)
			return
		}

		onSuccess(sess)
	})
	loginBtn.Importance = widget.HighImportance

	cardInner := container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		widget.NewForm(
			widget.NewFormItem("Username", username),
			widget.NewFormItem("Password", password),
		),
		layout.NewSpacer(),
		container.NewBorder(nil, nil, nil, loginBtn, status),
	)

	card := neuGlassCard(container.NewPadded(cardInner), fyne.NewSize(520, 0))

	return container.NewCenter(card)
}

