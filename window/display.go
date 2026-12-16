// Package window provides the core window and display structures,
// porting TkWindow and TkDisplay from Tk's tkInt.h.
package window

import (
	"log/slog"

	"github.com/takigo/takigo/platform"
)

// Display holds per-display state shared across all windows on a single
// display connection. Ports TkDisplay from tk/generic/tkInt.h.
type Display struct {
	Server platform.DisplayServer
	Name   string
	Screen int
	Depth  int

	// Window lookup: platform window ID -> *Window.
	Windows map[platform.WindowID]*Window

	// Root window of the default screen.
	RootWindow platform.WindowID

	// Pixel values.
	WhitePixel uint64
	BlackPixel uint64

	// WMAtoms caches package wm's interned atoms for this display, so
	// they live and die with it (wm cannot be imported here).
	WMAtoms any

	// AppName and AppClass are the application identity every toplevel on
	// this display gives the window manager: WM_CLASS res_name and res_class.
	// Desktop taskbars group windows by it, so all windows of one App share
	// the same pair and two Apps do not. An empty value falls back to the
	// executable's name (see wm.DefaultAppName).
	AppName  string
	AppClass string

	// DoWhenIdle, when set, schedules fn to run once the event loop is
	// idle. Geometry managers use it to coalesce re-layouts as Tk does
	// with Tcl_DoWhenIdle; with no loop (unit tests) they lay out at once.
	DoWhenIdle func(fn func())

	// destroyHooks run for every window destroyed on this display, before
	// the window's own hooks; see OnWindowDestroy.
	destroyHooks []func(*Window)

	// hooks are this display's own map, unmap and move hooks; see
	// OnMapped, OnUnmapped and OnMoved.
	hooks displayHooks

	// Logger reports the display's problems. It is nil until the App that
	// owns the display sets it, and then slog.Default().
	Logger *slog.Logger
}

// Log returns the display's logger, or the default one.
func (d *Display) Log() *slog.Logger {
	if d == nil || d.Logger == nil {
		return slog.Default()
	}
	return d.Logger
}

// OnWindowDestroy registers fn to run for every window destroyed on this
// display, after its descendants are gone and while it is still
// registered, so fn can deliver <Destroy> and drop per-window state
// (event handlers, bind tags, focus) as Tk_DestroyWindow does.
func (d *Display) OnWindowDestroy(fn func(*Window)) {
	d.destroyHooks = append(d.destroyHooks, fn)
}

// NewDisplay opens a display and initializes the Display struct.
func NewDisplay(server platform.DisplayServer) (*Display, error) {
	screen := server.DefaultScreen()

	d := &Display{
		Server:     server,
		Screen:     screen,
		Depth:      server.DefaultDepth(screen),
		Windows:    make(map[platform.WindowID]*Window),
		RootWindow: server.DefaultRootWindow(),
		WhitePixel: server.WhitePixel(screen),
		BlackPixel: server.BlackPixel(screen),
	}

	return d, nil
}

// Close closes the display connection.
func (d *Display) Close() {
	if d.Server != nil {
		d.Server.Close()
		d.Server = nil
	}
}

// RegisterWindow adds a window to the lookup table.
func (d *Display) RegisterWindow(wid platform.WindowID, w *Window) {
	d.Windows[wid] = w
}

// UnregisterWindow removes a window from the lookup table.
func (d *Display) UnregisterWindow(wid platform.WindowID) {
	delete(d.Windows, wid)
}

// LookupWindow finds a Window by its platform window ID.
func (d *Display) LookupWindow(wid platform.WindowID) *Window {
	return d.Windows[wid]
}
