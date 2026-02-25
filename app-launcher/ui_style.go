package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

func newMidnightGradient() *canvas.Raster {
	// High-contrast gradient from deep navy to near-black purple.
	c1 := color.NRGBA{R: 5, G: 7, B: 16, A: 255}
	c2 := color.NRGBA{R: 10, G: 5, B: 14, A: 255}
	accent := color.NRGBA{R: 56, G: 110, B: 255, A: 255}

	return canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		if w <= 0 || h <= 0 {
			return c1
		}
		tx := float64(x) / float64(w)
		ty := float64(y) / float64(h)
		t := (tx + ty) / 2.0

		lerp := func(a, b uint8, t float64) uint8 {
			return uint8(float64(a) + (float64(b)-float64(a))*t)
		}

		base := color.NRGBA{
			R: lerp(c1.R, c2.R, t),
			G: lerp(c1.G, c2.G, t),
			B: lerp(c1.B, c2.B, t),
			A: 255,
		}

		// Accent glow near top-left.
		glow := 1.0 - (tx*0.9 + ty*1.1)
		if glow < 0 {
			glow = 0
		}
		if glow > 1 {
			glow = 1
		}
		g := glow * 0.22
		return color.NRGBA{
			R: lerp(base.R, accent.R, g),
			G: lerp(base.G, accent.G, g),
			B: lerp(base.B, accent.B, g),
			A: 255,
		}
	})
}

func glassPanel(content fyne.CanvasObject) fyne.CanvasObject {
	// Glassmorphism: translucent fill + light border.
	back := canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 22})
	back.StrokeWidth = 1
	back.StrokeColor = color.NRGBA{R: 255, G: 255, B: 255, A: 48}
	back.CornerRadius = 18

	shine := canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 14})
	shine.CornerRadius = 18
	shine.SetMinSize(fyne.NewSize(0, 0))

	return container.NewMax(back, shine, content)
}

func neuGlassCard(content fyne.CanvasObject, minSize fyne.Size) fyne.CanvasObject {
	// Neumorphism-ish depth: subtle shadow under a glass panel.
	shadow := canvas.NewRectangle(color.NRGBA{R: 0, G: 0, B: 0, A: 70})
	shadow.CornerRadius = 22

	card := glassPanel(content)
	cardContainer := container.NewMax(card)

	minSizer := canvas.NewRectangle(color.Transparent)
	if minSize.Width > 0 || minSize.Height > 0 {
		minSizer.SetMinSize(minSize)
	}

	wrap := container.NewMax(
		minSizer,
		container.NewPadded(container.NewPadded(shadow)),
		cardContainer,
	)
	wrap = container.NewPadded(wrap)
	return wrap
}

