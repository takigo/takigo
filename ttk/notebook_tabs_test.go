package ttk_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/takigo/takigo/bind"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/ttk"
)

func TestNotebook_insertMoveForget(t *testing.T) {
	app := testutil.NewTestApp(t)
	nb := ttk.NewNotebook(app, "nb")
	a, b, c := ttk.NewFrame(nb, "a"), ttk.NewFrame(nb, "b"), ttk.NewFrame(nb, "c")

	var changed []int
	nb.OnTabChanged = func(i int) { changed = append(changed, i) }
	events := 0
	if err := app.Bind().BindWindow(nb, "<<"+ttk.NotebookTabChangedEvent+">>", func(*bind.EventData) bool {
		events++
		return false
	}); err != nil {
		t.Fatal(err)
	}

	nb.Add(a.Window(), "A")
	nb.Insert(0, b.Window(), "B") // before the selected tab
	if got := nb.Selected(); got != 1 {
		t.Fatalf("after inserting before the selected tab, Selected() = %d, want 1", got)
	}
	nb.Insert(9, c.Window(), "C")
	nb.Select(1) // selected already
	nb.Insert(2, a.Window(), "A")
	if got := nb.Selected(); got != 2 {
		t.Fatalf("after moving the selected tab last, Selected() = %d, want 2", got)
	}
	nb.Select(0)
	if err := nb.Forget(0); err != nil {
		t.Fatal(err)
	}
	if n, sel := nb.TabCount(), nb.Selected(); n != 2 || sel != 0 {
		t.Fatalf("after Forget: %d tabs, selected %d; want 2, 0", n, sel)
	}
	if err := nb.Forget(5); !errors.Is(err, ttk.ErrNoTab) {
		t.Errorf("Forget(5) = %v, want ErrNoTab", err)
	}
	if want := []int{0, 0, 0}; !slices.Equal(changed, want) {
		t.Errorf("OnTabChanged got %v, want %v", changed, want)
	}
	app.UpdateIdleTasks()
	if events != len(changed) {
		t.Errorf("%d <<NotebookTabChanged>> events, want %d", events, len(changed))
	}
}

func TestNotebook_indexAt(t *testing.T) {
	app := testutil.NewTestApp(t)
	nb := ttk.NewNotebook(app, "nb")
	a, b := ttk.NewFrame(nb, "a"), ttk.NewFrame(nb, "b")
	nb.Add(a.Window(), "First")
	nb.Add(b.Window(), "Second")
	app.UpdateIdleTasks()
	seen := []int{}
	for x := range 600 {
		if i, ok := nb.IndexAt(x, 5); ok && !slices.Contains(seen, i) {
			seen = append(seen, i)
		}
	}
	if !slices.Equal(seen, []int{0, 1}) {
		t.Errorf("from left to right the tabs %v, want [0 1]", seen)
	}
	for _, at := range [][2]int{{599, 5}, {-1, 5}, {5, 500}} {
		if i, ok := nb.IndexAt(at[0], at[1]); ok {
			t.Errorf("IndexAt(%d, %d) = %d, want none", at[0], at[1], i)
		}
	}
}
