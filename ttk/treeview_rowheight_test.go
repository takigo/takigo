package ttk_test

import (
	"testing"

	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/ttk"
)

func TestTreeview_rowHeightFromStyle(t *testing.T) {
	app := testutil.NewTestApp(t)
	ttk.ThemeFor(app).GetStyle("Tall.TTreeview").Defaults["-rowheight"] = 41
	height := func(opts ...ttk.TreeviewOption) int {
		one := ttk.NewTreeview(app, "a", append(opts, ttk.TreeviewHeight(1))...)
		two := ttk.NewTreeview(app, "b", append(opts, ttk.TreeviewHeight(2))...)
		return two.Window().ReqHeight - one.Window().ReqHeight
	}
	if got := height(ttk.TreeviewStyle("Tall.TTreeview")); got != 41 {
		t.Errorf("a row of a style with -rowheight 41 is %d high", got)
	}
	if got := height(); got == 41 || got < 5 {
		t.Errorf("a row of the plain style is %d high", got)
	}
}
