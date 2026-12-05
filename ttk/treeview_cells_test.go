package ttk_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/takigo/takigo"
	"github.com/takigo/takigo/event"
	"github.com/takigo/takigo/geometry/place"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/ttk"
)

func cellsTree(t *testing.T, opts ...ttk.TreeviewOption) (*takigo.App, *ttk.Treeview) {
	t.Helper()
	app := testutil.NewTestApp(t)
	tv := ttk.NewTreeview(app, "tv", append([]ttk.TreeviewOption{ttk.TreeviewColumns("a", "b", "c")}, opts...)...)
	for _, id := range []string{"r1", "r2", "r3"} {
		mustInsert(t, tv, "", -1, ttk.ItemID(id), ttk.ItemText(id), ttk.ItemValues("1", "2", "3"))
	}
	return app, tv
}

func TestTreeviewCellSelection(t *testing.T) {
	_, tv := cellsTree(t)
	selects := 0
	tv.OnSelect = func() { selects++ }

	check := func(step string, want ...ttk.Cell) {
		t.Helper()
		if got := tv.CellSelection(); !slices.Equal(got, want) {
			t.Errorf("%s: CellSelection = %v, want %v", step, got, want)
		}
	}

	if err := tv.CellSelectionSet(ttk.Cell{"r2", "b"}, ttk.Cell{"r1", "#1"}); err != nil {
		t.Fatal(err)
	}
	check("set", ttk.Cell{"r1", "a"}, ttk.Cell{"r2", "b"}) // tree order, columns by ID
	if !tv.CellSelected(ttk.Cell{"r1", "0"}) || tv.CellSelected(ttk.Cell{"r1", "b"}) {
		t.Error("CellSelected disagrees with CellSelection")
	}
	if err := tv.CellSelectionAdd(ttk.Cell{"r1", "c"}, ttk.Cell{"r1", "a"}); err != nil {
		t.Fatal(err)
	}
	check("add", ttk.Cell{"r1", "a"}, ttk.Cell{"r1", "c"}, ttk.Cell{"r2", "b"})
	if err := tv.CellSelectionToggle(ttk.Cell{"r1", "a"}, ttk.Cell{"r3", "#0"}); err != nil {
		t.Fatal(err)
	}
	check("toggle", ttk.Cell{"r1", "c"}, ttk.Cell{"r2", "b"}, ttk.Cell{"r3", "#0"})
	if err := tv.CellSelectionRemove(ttk.Cell{"r2", "b"}, ttk.Cell{"r2", "c"}); err != nil {
		t.Fatal(err)
	}
	check("remove", ttk.Cell{"r1", "c"}, ttk.Cell{"r3", "#0"})
	n := selects
	if err := tv.CellSelectionRemove(ttk.Cell{"r2", "b"}); err != nil || selects != n {
		t.Errorf("a remove that changes nothing: err %v, OnSelect calls %d -> %d", err, n, selects)
	}
	if n != 4 {
		t.Errorf("OnSelect ran %d times for four changes", n)
	}

	// Errors change nothing.
	for _, tc := range []struct {
		err, want error
	}{
		{tv.CellSelectionSet(ttk.Cell{"r1", "a"}, ttk.Cell{"nope", "a"}), ttk.ErrNoItem},
		{tv.CellSelectionAdd(ttk.Cell{"r1", "zz"}), ttk.ErrNoColumn},
		{tv.CellSelectionSetRange(ttk.Cell{"r1", "a"}, ttk.Cell{"r2", "#9"}), ttk.ErrNoColumn},
	} {
		if !errors.Is(tc.err, tc.want) {
			t.Errorf("err = %v, want %v", tc.err, tc.want)
		}
	}
	check("after errors", ttk.Cell{"r1", "c"}, ttk.Cell{"r3", "#0"})

	// Ranges: the rectangle between the cells in either order.
	if err := tv.CellSelectionSetRange(ttk.Cell{"r3", "#3"}, ttk.Cell{"r2", "b"}); err != nil {
		t.Fatal(err)
	}
	check("set range", ttk.Cell{"r2", "b"}, ttk.Cell{"r2", "c"}, ttk.Cell{"r3", "b"}, ttk.Cell{"r3", "c"})
	if err := tv.CellSelectionToggleRange(ttk.Cell{"r1", "a"}, ttk.Cell{"r2", "b"}); err != nil {
		t.Fatal(err)
	}
	check("toggle range", ttk.Cell{"r1", "a"}, ttk.Cell{"r1", "b"}, ttk.Cell{"r2", "c"},
		ttk.Cell{"r2", "a"}, ttk.Cell{"r3", "b"}, ttk.Cell{"r3", "c"})
	if err := tv.CellSelectionRemoveRange(ttk.Cell{"r1", "#0"}, ttk.Cell{"r3", "a"}); err != nil {
		t.Fatal(err)
	}
	check("remove range", ttk.Cell{"r1", "b"}, ttk.Cell{"r2", "c"}, ttk.Cell{"r3", "b"}, ttk.Cell{"r3", "c"})
	if err := tv.CellSelectionAddRange(ttk.Cell{"r1", "c"}, ttk.Cell{"r1", "c"}); err != nil {
		t.Fatal(err)
	}
	check("add range", ttk.Cell{"r1", "b"}, ttk.Cell{"r1", "c"}, ttk.Cell{"r2", "c"}, ttk.Cell{"r3", "b"}, ttk.Cell{"r3", "c"})

	// The item selection is separate.
	if len(tv.Selection()) != 0 {
		t.Errorf("Selection = %v, want none", tv.Selection())
	}

	// Deleting an item drops its cells; new -columns drop them all.
	n = selects
	if err := tv.Delete("r3"); err != nil {
		t.Fatal(err)
	}
	check("after Delete(r3)", ttk.Cell{"r1", "b"}, ttk.Cell{"r1", "c"}, ttk.Cell{"r2", "c"})
	if selects != n+1 {
		t.Error("deleting an item with selected cells did not report a selection change")
	}
	if err := tv.Configure(ttk.TreeviewColumns("x")); err != nil {
		t.Fatal(err)
	}
	check("after new -columns")
}

// A range only takes shown columns, and its columns are the shown ones
// between the two, in display order.
func TestTreeviewCellRangeShownColumns(t *testing.T) {
	_, tv := cellsTree(t, ttk.TreeviewDisplayColumns("c", "a"), ttk.TreeviewShow("headings"))
	if err := tv.CellSelectionSetRange(ttk.Cell{"r1", "a"}, ttk.Cell{"r1", "b"}); !errors.Is(err, ttk.ErrCellNotShown) {
		t.Errorf("range to a hidden column: err = %v, want ErrCellNotShown", err)
	}
	if err := tv.CellSelectionSetRange(ttk.Cell{"r1", "#0"}, ttk.Cell{"r1", "a"}); !errors.Is(err, ttk.ErrCellNotShown) {
		t.Errorf("range from the hidden tree column: err = %v, want ErrCellNotShown", err)
	}
	if err := tv.CellSelectionSetRange(ttk.Cell{"r1", "#1"}, ttk.Cell{"r2", "#2"}); err != nil {
		t.Fatal(err)
	}
	want := []ttk.Cell{{"r1", "c"}, {"r1", "a"}, {"r2", "c"}, {"r2", "a"}}
	if got := tv.CellSelection(); !slices.Equal(got, want) {
		t.Errorf("CellSelection = %v, want %v", got, want)
	}
	// Single cells may be in hidden columns, as in Tk.
	if err := tv.CellSelectionSet(ttk.Cell{"r1", "b"}); err != nil {
		t.Errorf("CellSelectionSet of a hidden column: %v", err)
	}
}

// Clicks and keys with -selecttype cell select cells as treeview.tcl does.
func TestTreeviewCellBindings(t *testing.T) {
	app, tv := cellsTree(t, ttk.TreeviewSelectType(ttk.TreeSelectCell))
	for _, id := range []string{"#0", "a", "b", "c"} {
		if err := tv.ColumnConfigure(id, ttk.ColWidth(60), ttk.ColStretch(false)); err != nil {
			t.Fatal(err)
		}
	}
	place.Place(tv, place.X(0), place.Y(0), place.Width(260), place.Height(200))
	app.UpdateIdleTasks()

	d := app.Dispatcher()
	center := func(c ttk.Cell) (int, int) {
		x, y, w, h, ok := tv.BBox(c.Item, c.Column)
		if !ok {
			t.Fatalf("BBox(%v) not visible", c)
		}
		return x + w/2, y + h/2
	}
	var now platform.Timestamp
	click := func(c ttk.Cell, state uint) {
		x, y := center(c)
		now += 1000 // never a double click
		d.Dispatch(&event.Event{Type: event.ButtonPressType, Window: tv.Win.PlatformID, Button: 1, X: x, Y: y, State: state, Time: now})
		d.Dispatch(&event.Event{Type: event.ButtonReleaseType, Window: tv.Win.PlatformID, Button: 1, X: x, Y: y, State: state, Time: now})
	}
	key := func(ks platform.KeySym) {
		d.Dispatch(&event.Event{Type: event.KeyPressType, Window: tv.Win.PlatformID, KeySym: ks})
	}
	check := func(step string, want ...ttk.Cell) {
		t.Helper()
		if got := tv.CellSelection(); !slices.Equal(got, want) {
			t.Errorf("%s: CellSelection = %v, want %v", step, got, want)
		}
	}

	if c, ok := tv.IdentifyCell(center(ttk.Cell{"r2", "b"})); !ok || c != (ttk.Cell{"r2", "#2"}) {
		t.Errorf("IdentifyCell = %v, %v; want {r2 #2}", c, ok)
	}

	click(ttk.Cell{"r1", "a"}, 0)
	check("click", ttk.Cell{"r1", "a"})
	if tv.Focus() != "r1" || len(tv.Selection()) != 0 {
		t.Errorf("click: focus %q, item selection %v", tv.Focus(), tv.Selection())
	}
	click(ttk.Cell{"r2", "b"}, platform.ShiftMask)
	check("shift-click", ttk.Cell{"r1", "a"}, ttk.Cell{"r1", "b"}, ttk.Cell{"r2", "a"}, ttk.Cell{"r2", "b"})
	click(ttk.Cell{"r3", "c"}, platform.ControlMask)
	check("control-click", ttk.Cell{"r1", "a"}, ttk.Cell{"r1", "b"}, ttk.Cell{"r2", "a"}, ttk.Cell{"r2", "b"}, ttk.Cell{"r3", "c"})
	// After a toggle the anchor adds instead of setting.
	click(ttk.Cell{"r3", "b"}, platform.ShiftMask)
	check("shift-click after toggle", ttk.Cell{"r1", "a"}, ttk.Cell{"r1", "b"}, ttk.Cell{"r2", "a"},
		ttk.Cell{"r2", "b"}, ttk.Cell{"r3", "c"}, ttk.Cell{"r3", "b"})

	click(ttk.Cell{"r2", "b"}, 0)
	key(platform.XK_Right)
	check("Right", ttk.Cell{"r2", "c"})
	key(platform.XK_Right) // already the last column
	check("Right at the last column", ttk.Cell{"r2", "c"})
	key(platform.XK_Down)
	check("Down", ttk.Cell{"r3", "c"})
	key(platform.XK_Left)
	key(platform.XK_Left)
	key(platform.XK_Left)
	check("Left to the tree column", ttk.Cell{"r3", "#0"})
	key(platform.XK_Left)
	check("Left at the tree column", ttk.Cell{"r3", "#0"})
	if tv.Focus() != "r3" {
		t.Errorf("focus %q after the keys, want r3", tv.Focus())
	}
}

// A selected cell is drawn like a selected row, over its column only.
func TestTreeviewCellSelectionDrawn(t *testing.T) {
	app, tv := cellsTree(t)
	for _, id := range []string{"#0", "a", "b", "c"} {
		if err := tv.ColumnConfigure(id, ttk.ColWidth(60), ttk.ColStretch(false)); err != nil {
			t.Fatal(err)
		}
	}
	place.Place(tv, place.X(0), place.Y(0), place.Width(260), place.Height(200))
	if err := tv.SelectionSet("r2"); err != nil {
		t.Fatal(err)
	}
	if err := tv.CellSelectionSet(ttk.Cell{"r1", "b"}, ttk.Cell{"r3", "#0"}); err != nil {
		t.Fatal(err)
	}
	app.UpdateIdleTasks()
	img := testutil.Grab(t, app, tv.Win)

	// Sample the left padding of each cell, where no text is drawn.
	at := func(c ttk.Cell) [4]uint8 {
		x, y, _, h, ok := tv.BBox(c.Item, c.Column)
		if !ok {
			t.Fatalf("BBox(%v) not visible", c)
		}
		if c.Column == "#0" {
			x = 2 // BBox of #0 starts after the indent; the cell starts at the field border
		}
		o := img.PixOffset(x+1, y+h/2)
		return [4]uint8(img.Pix[o : o+4])
	}
	selected := at(ttk.Cell{"r2", "a"}) // the item-selected row
	plain := at(ttk.Cell{"r1", "a"})
	if selected == plain {
		t.Fatalf("selected row and plain cell have the same colour %v", plain)
	}
	for _, c := range []ttk.Cell{{"r1", "b"}, {"r3", "#0"}} {
		if got := at(c); got != selected {
			t.Errorf("selected cell %v drawn %v, want the selected background %v", c, got, selected)
		}
	}
	for _, c := range []ttk.Cell{{"r1", "c"}, {"r3", "a"}} {
		if got := at(c); got != plain {
			t.Errorf("unselected cell %v drawn %v, want the field background %v", c, got, plain)
		}
	}
}
