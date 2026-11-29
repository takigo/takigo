package ttk_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/takigo/takigo/ttk"
)

func TestTreeviewItemHidden(t *testing.T) {
	// r1..r10 under the root; r3 gets open children r3.1 and r3.2.
	app, tv := titleTree(t, ttk.TreeviewHeight(4))
	for _, id := range []string{"r3.1", "r3.2"} {
		mustInsert(t, tv, "r3", -1, ttk.ItemID(id), ttk.ItemText(id))
	}
	if err := tv.SetItemOpen("r3", true); err != nil {
		t.Fatal(err)
	}
	mustInsert(t, tv, "", 1, ttk.ItemID("h"), ttk.ItemText("h"), ttk.ItemHidden(true))
	app.UpdateIdleTasks()
	_, y0, _, h, _ := tv.BBox("r1", "")
	rows := func() []string {
		var ids []string
		for i := range 4 {
			ids = append(ids, tv.IdentifyItem(y0+i*h+h/2))
		}
		return ids
	}

	if got, want := rows(), []string{"r1", "r2", "r3", "r3.1"}; !slices.Equal(got, want) {
		t.Errorf("an item inserted hidden is shown: rows %v, want %v", got, want)
	}
	// A hidden parent hides its open children; the item stays in the tree.
	if err := tv.SetItemHidden("r3", true); err != nil {
		t.Fatal(err)
	}
	app.UpdateIdleTasks()
	if got, want := rows(), []string{"r1", "r2", "r4", "r5"}; !slices.Equal(got, want) {
		t.Errorf("after hiding r3 rows show %v, want %v", got, want)
	}
	if !slices.Contains(tv.Children(""), "r3") || tv.Parent("r3.1") != "r3" {
		t.Error("hiding r3 took it out of the tree")
	}
	for _, id := range []string{"h", "r3", "r3.2"} {
		if _, _, _, _, ok := tv.BBox(id, ""); ok {
			t.Errorf("BBox(%s) of a hidden item is visible", id)
		}
	}
	// 9 shown rows, 4 in view.
	if first, last := tv.YVisibleRange(); first != 0 || last != 4.0/9 {
		t.Errorf("YVisibleRange = %v %v, want 0 %v", first, last, 4.0/9)
	}
	// See does not scroll to a hidden item.
	if err := tv.See("r3.2"); err != nil {
		t.Fatal(err)
	}
	if got := rows()[0]; got != "r1" {
		t.Errorf("See of a hidden item scrolled: row 0 shows %s", got)
	}

	if err := tv.SetItemHidden("r3", false); err != nil {
		t.Fatal(err)
	}
	app.UpdateIdleTasks()
	if got, want := rows(), []string{"r1", "r2", "r3", "r3.1"}; !slices.Equal(got, want) {
		t.Errorf("after showing r3 again rows show %v, want %v", got, want)
	}

	// Hiding the root hides everything.
	if err := tv.SetItemHidden("", true); err != nil {
		t.Fatal(err)
	}
	app.UpdateIdleTasks()
	if got := tv.IdentifyItem(y0 + h/2); got != "" {
		t.Errorf("with the root hidden row 0 shows %s", got)
	}

	if err := tv.SetItemHidden("nope", true); !errors.Is(err, ttk.ErrNoItem) {
		t.Errorf("SetItemHidden of an unknown item: %v, want ErrNoItem", err)
	}
}
