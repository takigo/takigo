package takigo_test

import (
	"bytes"
	"testing"

	takigo "github.com/takigo/takigo"
	"github.com/takigo/takigo/internal/testutil"
	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/widget/toplevel"
	"github.com/takigo/takigo/wm"
)

func newWMClassApp(t *testing.T, opts ...takigo.AppOption) *takigo.App {
	t.Helper()
	testutil.RequireDisplay(t)
	all := append([]takigo.AppOption{takigo.Title("class"), takigo.Size(100, 100)}, opts...)
	app, err := takigo.NewApp(all...)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Destroy)
	return app
}

// readWMClass reads the two strings of a window's WM_CLASS property.
func readWMClass(t *testing.T, app *takigo.App, win platform.WindowID) (name, class string) {
	t.Helper()
	srv := app.Server()
	data, _, format := srv.GetWindowProperty(win, srv.InternAtom("WM_CLASS", false), 0, 256, false)
	if format != 8 {
		t.Fatalf("WM_CLASS format = %d, %q", format, data)
	}
	parts := bytes.SplitN(data, []byte{0}, 3)
	if len(parts) < 2 {
		t.Fatalf("WM_CLASS = %q, want res_name and res_class", data)
	}
	return string(parts[0]), string(parts[1])
}

// Two apps get different WM_CLASS classes, and a secondary toplevel keeps
// its app's class, so a taskbar groups windows by app.
func TestWMClassGroupsByApp(t *testing.T) {
	skipUnlessX11(t)
	testutil.Settle()
	alpha := newWMClassApp(t, takigo.AppName("alpha"))
	beta := newWMClassApp(t, takigo.AppName("beta"))
	about := toplevel.New(alpha, "about")

	nameA, classA := readWMClass(t, alpha, alpha.Root().PlatformID)
	nameB, classB := readWMClass(t, beta, beta.Root().PlatformID)
	nameTop, classTop := readWMClass(t, alpha, about.Window().PlatformID)
	if nameA != "alpha" || classA != "Alpha" {
		t.Errorf("alpha WM_CLASS = %q, %q, want alpha Alpha", nameA, classA)
	}
	if nameB != "beta" || classB != "Beta" {
		t.Errorf("beta WM_CLASS = %q, %q, want beta Beta", nameB, classB)
	}
	if classA == classB {
		t.Errorf("both apps have WM_CLASS class %q", classA)
	}
	if nameTop != nameA || classTop != classA {
		t.Errorf("alpha toplevel WM_CLASS = %q, %q, want %q, %q", nameTop, classTop, nameA, classA)
	}
}

func TestWMClassOption(t *testing.T) {
	skipUnlessX11(t)
	testutil.Settle()
	app := newWMClassApp(t, takigo.AppName("telesapr"), takigo.ClassName("TeleSAPR"))
	about := toplevel.New(app, "about")
	for _, win := range []platform.WindowID{app.Root().PlatformID, about.Window().PlatformID} {
		name, class := readWMClass(t, app, win)
		if name != "telesapr" || class != "TeleSAPR" {
			t.Errorf("WM_CLASS = %q, %q, want telesapr TeleSAPR", name, class)
		}
	}
}

func TestWMClassDefault(t *testing.T) {
	skipUnlessX11(t)
	testutil.Settle()
	app := newWMClassApp(t)
	name, class := readWMClass(t, app, app.Root().PlatformID)
	wantName := wm.DefaultAppName()
	wantClass := wm.DefaultAppClass(wantName)
	if name != wantName || class != wantClass {
		t.Errorf("WM_CLASS = %q, %q, want %q, %q", name, class, wantName, wantClass)
	}
	if wantClass != "Takigo" && class == "Takigo" {
		t.Errorf("default WM_CLASS class is still the shared %q", class)
	}
}
