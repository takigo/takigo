package ttk_test

import (
	"testing"

	"github.com/takigo/takigo/event"
	"github.com/takigo/takigo/geometry"
	"github.com/takigo/takigo/geometry/pack"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/ttk"
	"github.com/takigo/takigo/widget"
)

func TestToggleswitchFromTheKeyboard(t *testing.T) {
	app := testutil.NewTestApp(t)
	entry, on := ttk.NewEntry(app, "entry"), widget.NewVariable(false)
	toggle := ttk.NewToggleswitch(app, "toggle", ttk.ToggleswitchVar(on))
	pack.Pack(geometry.Group{entry, toggle})
	app.UpdateIdleTasks()
	widget.Focus(app, entry.Win)
	app.FocusManager().FocusNext(entry.Win)
	if at := widget.FocusWindow(app); at != toggle.Win {
		t.Fatalf("Tab leads to %v", at.PathName)
	}
	press := func() {
		app.Dispatcher().Dispatch(&event.Event{Type: event.KeyPressType, Window: toggle.Win.PlatformID, KeySym: platform.XK_space})
	}
	if press(); !on.Get() {
		t.Error("the space key does not switch it on")
	}
	if press(); on.Get() {
		t.Error("the space key does not switch it off")
	}
	toggle.ChangeState(ttk.StateDisabled, 0)
	if press(); on.Get() {
		t.Error("the space key switches a disabled one")
	}
}
