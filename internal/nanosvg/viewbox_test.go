package nanosvg

import (
	"bytes"
	"testing"
)

// raster draws an SVG document of the given attributes at its own size.
func raster(t *testing.T, attrs, body string) ([]uint8, int, int) {
	t.Helper()
	img, err := Parse(`<svg xmlns="http://www.w3.org/2000/svg" ` + attrs + `>` + body + `</svg>`)
	if err != nil {
		t.Fatal(err)
	}
	w, h := Size(img, 1)
	return Rasterize(img, 1, w, h), w, h
}

func TestParse_viewBoxScales(t *testing.T) {
	const small = `<path d="M1 1 L9 1 L9 9 L1 9 Z" fill="none" stroke="#f00" stroke-width="2"/>`
	const large = `<path d="M2 2 L18 2 L18 18 L2 18 Z" fill="none" stroke="#f00" stroke-width="4"/>`
	want, _, _ := raster(t, `width="20" height="20"`, large)
	for name, attrs := range map[string]string{
		"scaled": `width="20" height="20" viewBox="0 0 10 10"`,
		"commas": `width="20" height="20" viewBox="0,0,10,10"`,
	} {
		if got, _, _ := raster(t, attrs, small); !bytes.Equal(got, want) {
			t.Errorf("%s: a viewBox of half the size does not draw at double scale", name)
		}
	}
	if _, w, h := raster(t, `viewBox="0 0 10 12"`, small); w != 10 || h != 12 {
		t.Errorf("without width and height the size is %dx%d, want that of the viewBox", w, h)
	}
}

func TestParse_viewBoxAligns(t *testing.T) {
	const box = `<rect x="5" y="5" width="10" height="10" fill="#00f"/>`
	for preserve, x := range map[string]int{"": 10, "xMinYMid meet": 0, "xMaxYMid": 20} {
		px, w, _ := raster(t, `width="30" height="10" viewBox="5 5 10 10" preserveAspectRatio="`+preserve+`"`, box)
		for _, at := range []struct {
			x    int
			full bool
		}{{x + 5, true}, {(x + 15) % 30, false}} {
			if full := pixel(px, w, at.x, 5)[3] == 255; full != at.full {
				t.Errorf("%q: pixel %d drawn = %v, want %v", preserve, at.x, full, at.full)
			}
		}
	}
}

func TestParse_viewBoxScalesGradients(t *testing.T) {
	grad := func(x2 string) string {
		return `<linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="` + x2 + `" y2="0">` +
			`<stop offset="0" stop-color="#000"/><stop offset="1" stop-color="#fff"/></linearGradient>`
	}
	got, w, _ := raster(t, `width="20" height="20" viewBox="0 0 10 10"`, grad("10")+`<rect width="10" height="10" fill="url(#g)"/>`)
	want, _, _ := raster(t, `width="20" height="20"`, grad("20")+`<rect width="20" height="20" fill="url(#g)"/>`)
	for x := range w {
		if d := int(pixel(got, w, x, 10)[0]) - int(pixel(want, w, x, 10)[0]); d < -2 || d > 2 {
			t.Fatalf("at %d the gradient is off by %d", x, d)
		}
	}
}
