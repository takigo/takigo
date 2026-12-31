package takigo_test

import (
	"testing"

	"github.com/takigo/takigo/geometry"
	"github.com/takigo/takigo/geometry/pack"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/widget/frame"
	"github.com/takigo/takigo/widget/text"
	"github.com/takigo/takigo/window"
)

// TestTextWindowFollowsItsRequest checks that a window embedded in a text gets
// the size that it asks for later (textWind.c, EmbWinRequestProc), and that the
// text forgets a window that is destroyed (EmbWinLostContentProc).
func TestTextWindowFollowsItsRequest(t *testing.T) {
	app := testutil.NewTestApp(t)
	tw := text.New(app, "t", text.Width(40), text.Height(20))
	pack.Pack(tw)
	if err := tw.Insert("1.0", "before\n\nafter"); err != nil {
		t.Fatal(err)
	}
	f := frame.New(tw, "f", frame.Width(30), frame.Height(20))
	if err := tw.WindowCreate("2.0", f.Win); err != nil {
		t.Fatal(err)
	}
	app.UpdateIdleTasks()
	if f.Win.Width != 30 || f.Win.Height != 20 {
		t.Fatalf("the window is %dx%d, want 30x20", f.Win.Width, f.Win.Height)
	}
	_, below, _, _, _, _ := tw.DLineInfo("3.0")

	geometry.GeometryRequest(f.Win, 90, 120)
	app.UpdateIdleTasks()
	if f.Win.Width != 90 || f.Win.Height != 120 {
		t.Errorf("the window is %dx%d after it asked for 90x120", f.Win.Width, f.Win.Height)
	}
	if _, y, _, _, _, _ := tw.DLineInfo("3.0"); y < below+80 {
		t.Errorf("the line below is at %d, was at %d: the window covers it", y, below)
	}

	window.DestroyWindow(f.Win)
	app.UpdateIdleTasks()
	if _, y, _, _, _, _ := tw.DLineInfo("3.0"); y >= below+80 {
		t.Errorf("the line below stays at %d without the window", y)
	}
}
