package ttk_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/takigo/takigo"
	"github.com/takigo/takigo/geometry/place"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/ttk"
)

// titleTree is the setup of treeview-identify-10: columns #0 A B C, 50
// pixels each, in a treeview 150 wide.
func titleTree(t *testing.T, opts ...ttk.TreeviewOption) (*takigo.App, *ttk.Treeview) {
	t.Helper()
	app := testutil.NewTestApp(t)
	tv := ttk.NewTreeview(app, "tv", append([]ttk.TreeviewOption{ttk.TreeviewColumns("A", "B", "C")}, opts...)...)
	for _, id := range []string{"#0", "A", "B", "C"} {
		if err := tv.ColumnConfigure(id, ttk.ColWidth(50), ttk.ColStretch(false)); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 10 {
		id := fmt.Sprintf("r%d", i+1)
		mustInsert(t, tv, "", -1, ttk.ItemID(id), ttk.ItemText(id), ttk.ItemValues("a", "b", "c"))
	}
	place.Place(tv, place.X(0), place.Y(0), place.Width(150))
	app.UpdateIdleTasks()
	return app, tv
}

func TestTreeviewTitleColumnsIdentify(t *testing.T) {
	app, tv := titleTree(t, ttk.TreeviewTitleColumns(1))
	_, y, _, _, _ := tv.BBox("r2", "")
	var got [][4]string
	for _, xoffs := range []int{0, 25, 50} {
		tv.XView(xoffs)
		app.UpdateIdleTasks()
		got = append(got,
			[4]string{tv.IdentifyRegion(10, 10).String(), tv.IdentifyColumn(10), tv.IdentifyRegion(60, 10).String(), tv.IdentifyColumn(60)},
			[4]string{tv.IdentifyRegion(10, y).String(), tv.IdentifyColumn(10), tv.IdentifyRegion(60, y).String(), tv.IdentifyColumn(60)})
	}
	want := [][4]string{
		{"heading", "#0", "heading", "#1"}, {"tree", "#0", "cell", "#1"},
		{"heading", "#0", "heading", "#1"}, {"tree", "#0", "cell", "#1"},
		{"heading", "#0", "heading", "#2"}, {"tree", "#0", "cell", "#2"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("identify = %v,\nwant %v", got, want)
	}
}

func TestTreeviewTitleColumnsBBox(t *testing.T) {
	app, tv := titleTree(t)
	base, _, _, _, _ := tv.BBox("r1", "#0")
	var got []int
	for tc := range 4 {
		if err := tv.Configure(ttk.TreeviewTitleColumns(tc)); err != nil {
			t.Fatal(err)
		}
		for _, xoffs := range []int{0, 25, 50} {
			tv.XView(xoffs)
			app.UpdateIdleTasks()
			for _, col := range []string{"#0", "A", "B", "C"} {
				x, _, _, _, _ := tv.BBox("r1", col)
				got = append(got, x-base)
			}
		}
	}
	// treeview-identify-10b
	want := []int{0, 50, 100, 150, -25, 25, 75, 125, -50, 0, 50, 100,
		0, 50, 100, 150, 0, 25, 75, 125, 0, 0, 50, 100,
		0, 50, 100, 150, 0, 50, 75, 125, 0, 50, 50, 100,
		0, 50, 100, 150, 0, 50, 100, 125, 0, 50, 100, 101}
	if !slices.Equal(got, want) {
		t.Errorf("bbox x = %v,\nwant %v", got, want)
	}

	// treeview-identify-10c: more title columns than columns cannot scroll.
	if err := tv.Configure(ttk.TreeviewTitleColumns(10)); err != nil {
		t.Fatal(err)
	}
	for _, xoffs := range []int{0, 50} {
		tv.XView(xoffs)
		app.UpdateIdleTasks()
		if first, last := tv.XVisibleRange(); first != 0 || last != 1 {
			t.Errorf("xview %d: XVisibleRange = %v %v, want 0 1", xoffs, first, last)
		}
	}
}

func TestTreeviewTitleColumnsHiddenTree(t *testing.T) {
	// The tree column counts towards -titlecolumns even when hidden.
	app, tv := titleTree(t, ttk.TreeviewShow("headings"), ttk.TreeviewTitleColumns(1))
	tv.XView(25)
	app.UpdateIdleTasks()
	if x, _, _, _, _ := tv.BBox("r1", "A"); x != 1-25 {
		t.Errorf("-titlecolumns 1 without the tree: A at x %d, want it scrolled to %d", x, 1-25)
	}
	if err := tv.Configure(ttk.TreeviewTitleColumns(2)); err != nil {
		t.Fatal(err)
	}
	app.UpdateIdleTasks()
	if x, _, _, _, _ := tv.BBox("r1", "A"); x != 1 {
		t.Errorf("-titlecolumns 2 without the tree: A at x %d, want 1", x)
	}
}

func TestTreeviewTitleItems(t *testing.T) {
	app, tv := titleTree(t, ttk.TreeviewHeight(4), ttk.TreeviewTitleItems(2))
	_, y0, _, h, ok := tv.BBox("r1", "")
	if !ok {
		t.Fatal("r1 not visible")
	}
	rowItems := func() []string {
		var ids []string
		for i := range 4 {
			ids = append(ids, tv.IdentifyItem(y0+i*h+h/2))
		}
		return ids
	}

	tv.YView(3)
	app.UpdateIdleTasks()
	if got, want := rowItems(), []string{"r1", "r2", "r6", "r7"}; !slices.Equal(got, want) {
		t.Errorf("after YView(3) rows show %v, want %v", got, want)
	}
	if _, y, _, _, ok := tv.BBox("r6", ""); !ok || y != y0+2*h {
		t.Errorf("BBox(r6) y %d ok %v, want %d", y, ok, y0+2*h)
	}
	if _, _, _, _, ok := tv.BBox("r3", ""); ok {
		t.Error("BBox(r3) visible while scrolled under the title rows")
	}
	// 8 scrollable rows, 2 of them in view.
	if first, last := tv.YVisibleRange(); first != 3.0/8 || last != 5.0/8 {
		t.Errorf("YVisibleRange = %v %v, want %v %v", first, last, 3.0/8, 5.0/8)
	}

	// See leaves the view alone for a title item and scrolls the others.
	if err := tv.See("r1"); err != nil {
		t.Fatal(err)
	}
	if got := rowItems()[2]; got != "r6" {
		t.Errorf("See(r1) scrolled: row 2 shows %s", got)
	}
	if err := tv.See("r10"); err != nil {
		t.Fatal(err)
	}
	if got, want := rowItems(), []string{"r1", "r2", "r9", "r10"}; !slices.Equal(got, want) {
		t.Errorf("after See(r10) rows show %v, want %v", got, want)
	}
	if err := tv.See("r3"); err != nil {
		t.Fatal(err)
	}
	if got := rowItems()[2]; got != "r3" {
		t.Errorf("after See(r3) row 2 shows %s", got)
	}

	// As in UpdatePositionItem, nothing is a title row without an item
	// after the title items.
	if err := tv.Configure(ttk.TreeviewTitleItems(10)); err != nil {
		t.Fatal(err)
	}
	tv.YView(6)
	app.UpdateIdleTasks()
	if got := rowItems()[0]; got != "r7" {
		t.Errorf("-titleitems 10 of 10 items: row 0 shows %s, want r7", got)
	}
}

func TestTreeviewTitleOptionsRange(t *testing.T) {
	_, tv := titleTree(t, ttk.TreeviewTitleColumns(1), ttk.TreeviewTitleItems(1))
	if err := tv.Configure(ttk.TreeviewTitleColumns(-1)); err == nil {
		t.Error("-titlecolumns -1 accepted")
	}
	if err := tv.Configure(ttk.TreeviewTitleItems(-1)); err == nil {
		t.Error("-titleitems -1 accepted")
	}
	tv.XView(50)
	tv.YView(3)
	if x, _, _, _, _ := tv.BBox("r1", "#0"); x != 1 {
		t.Errorf("the refused -titlecolumns changed the title columns: #0 at x %d", x)
	}
	if _, _, _, _, ok := tv.BBox("r1", ""); !ok {
		t.Error("the refused -titleitems changed the title items: r1 scrolled away")
	}
}

func TestTreeviewTitleDrawn(t *testing.T) {
	app, tv := titleTree(t, ttk.TreeviewHeight(4), ttk.TreeviewTitleColumns(1), ttk.TreeviewTitleItems(1))
	_, y0, _, h, _ := tv.BBox("r1", "")
	if err := tv.SelectionSet("r1"); err != nil {
		t.Fatal(err)
	}
	if err := tv.CellSelectionSet(ttk.Cell{"r4", "#0"}); err != nil {
		t.Fatal(err)
	}
	// The rows show r1 (a title item), then r4, r5, r6.
	tv.XView(50)
	tv.YView(2)
	img := testutil.Grab(t, app, tv.Win)
	at := func(x, row int) [4]uint8 {
		o := img.PixOffset(x, y0+row*h+h/2)
		return [4]uint8(img.Pix[o : o+4])
	}
	plain, selected := at(2, 2), at(2, 1) // the left edge of the title column
	if plain == selected {
		t.Errorf("the selected title cell of r4 drawn %v like r5's: it scrolled away", selected)
	}
	if got := at(140, 0); got != selected {
		t.Errorf("the selected title item r1 drawn %v, want %v: it scrolled away", got, selected)
	}
}
