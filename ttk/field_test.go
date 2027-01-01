package ttk_test

import (
	"image"
	"strings"
	"testing"

	"github.com/takigo/takigo/geometry"
	"github.com/takigo/takigo/geometry/pack"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/ttk"
	"github.com/takigo/takigo/window"
)

// A long text stays left of the arrows, where ttkEntry.c clips it.
func TestLongTextLeavesTheArrows(t *testing.T) {
	testutil.RequireDisplay(t) // a skip inside grab would leave its image nil
	grab := func(t *testing.T, kind, text string) (img *image.NRGBA) {
		t.Run(text[:1]+kind, func(t *testing.T) {
			app := testutil.NewTestApp(t)
			var win *window.Window
			if kind == "combobox" {
				w := ttk.NewCombobox(app, "w")
				w.Set(text)
				pack.Pack(geometry.Group{w})
				win = w.Win
			} else {
				w := ttk.NewSpinbox(app, "w")
				w.Set(text)
				pack.Pack(geometry.Group{w})
				win = w.Win
			}
			img = testutil.Grab(t, app, win)
		})
		return img
	}
	for _, kind := range []string{"combobox", "spinbox"} {
		short, long := grab(t, kind, "W"), grab(t, kind, strings.Repeat("W", 60))
		differ, size := 0, short.Bounds().Size()
		for x := size.X - 10; x < size.X; x++ {
			for y := range size.Y {
				if short.NRGBAAt(x, y) != long.NRGBAAt(x, y) {
					differ++
				}
			}
		}
		if differ > 0 {
			t.Errorf("the text of the %s covers %d pixels of its arrows", kind, differ)
		}
	}
}
