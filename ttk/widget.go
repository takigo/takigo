// Package ttk implements themed (Tile) widgets with a theme engine, layout
// engine, state system, and element interface. It ports tk/generic/ttk/*.c.
package ttk

import (
	"strings"

	"github.com/takigo/takigo/event"
	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/widget"
	"github.com/takigo/takigo/window"
)

// TtkWidget is the base struct for all TTK themed widgets.
type TtkWidget struct {
	Win       *window.Window
	App       widget.AppContext
	State     State
	Layout    *Layout
	Theme     *Theme
	StyleName string
	Context   *DrawContext

	widget.OptionErrors

	// LabelFactory is set by widgets that use a bound label element (Button, Label, Menubutton).
	// Used by RefreshTheme to rebuild the layout with the correct label provider.
	LabelFactory ElementFactory

	// Double-buffering pixmap.
	pixmap  platform.PixmapID
	pixmapW int
	pixmapH int

	needRedraw bool // a redisplay is queued for idle time
	destroyed  bool

	// widgetOpts holds widget-level element options (e.g. a label's
	// -padding or -wraplength). Tk resolves element options on the widget
	// before its style, so this is a child style layered over the real one.
	widgetOpts *Style

	// styleSet records that the user chose the style with the widget's
	// -style option. Widgets that derive their style from -orient keep
	// the user's style when it is set.
	styleSet bool

	// reconfigure re-runs the concrete widget's Configure with no options,
	// which recomputes its size and redisplays it; set by widgets that
	// have one.
	reconfigure func()

	// DisplayFunc is the concrete widget's Display method.
	// Set by widgets with custom Display (notebook, scrollbar, etc.)
	// so ChangeState calls the right method.
	DisplayFunc func()
}

// InitTtkWidget sets up a TTK widget: resolves style, creates layout, binds events.
func InitTtkWidget(w *TtkWidget, win *window.Window, app widget.AppContext, styleName string) {
	initTtkBase(w, win, app, styleName)
	if w.Theme == nil {
		return
	}
	if tmpl := w.Theme.GetLayout(styleName); tmpl != nil {
		w.Layout = NewLayout(tmpl, w.Theme, w.Context, w.Context.Style)
	}
	w.updateReqFromLayout()
}

// initTtkBase is InitTtkWidget without the layout, for widgets that build
// their own (with a bound label element) once their options are applied.
func initTtkBase(w *TtkWidget, win *window.Window, app widget.AppContext, styleName string) {
	win.OnDestroy(w.Destroy)
	w.Win = win
	w.App = app
	w.StyleName = styleName
	w.Theme = ThemeFor(app)
	win.SetValue(ttkWidgetKey, w)
	if win.Class == "" {
		win.Class = classForStyle(styleName)
	}
	bindTtkCommon(w, app)

	if w.Theme == nil {
		return
	}

	style := w.Theme.ResolveStyle(styleName)

	w.Context = &DrawContext{
		Display: win.Display.Server,
		Depth:   win.Depth,
		Style:   style,
	}

	// Set window background from style.
	bg := LookupColor(style, "-background", 0, 0xd9d9d9)
	win.SetBackgroundPixel(bg)
}

// updateReqFromLayout sets the window's request from the layout's size.
func (w *TtkWidget) updateReqFromLayout() {
	if w.Layout == nil {
		return
	}
	rw, rh := w.Layout.Size(w.State)
	if rw > 0 {
		w.Win.ReqWidth = rw
	}
	if rh > 0 {
		w.Win.ReqHeight = rh
	}
}

// resize recomputes the size request with compute and re-runs the parent's
// geometry manager when it changed, as TtkResizeWidget does.
func (w *TtkWidget) resize(compute func()) {
	win := w.Win
	reqW, reqH := win.ReqWidth, win.ReqHeight
	compute()
	if (win.ReqWidth != reqW || win.ReqHeight != reqH) && win.GeomManager != nil {
		win.GeomManager.RequestProc(win)
	}
}

// configure applies opts to w and then does what TtkWidgetConfigureCommand
// does with STYLE_CHANGED and GEOMETRY_CHANGED: sync derives state from the
// new option values (it may change StyleName), the layout is rebuilt when
// the style name changed, size recomputes the request (the layout's when
// nil), content and parent are re-arranged when margins or request changed,
// and a redisplay is queued.
func configure[W any, O ~func(W)](tw *TtkWidget, w W, opts []O, sync, size func()) error {
	win := tw.Win
	style := tw.StyleName
	reqW, reqH := win.ReqWidth, win.ReqHeight
	insets := win.ContentInsets()
	tw.BeginOptions()
	for _, opt := range opts {
		opt(w)
	}
	err := tw.EndOptions()
	if sync != nil {
		sync()
	}
	if tw.StyleName != style {
		tw.RefreshTheme()
	}
	if size == nil {
		size = tw.updateReqFromLayout
	}
	size()
	if win.ContentInsets() != insets {
		win.NotifyConfigure()
	}
	if (win.ReqWidth != reqW || win.ReqHeight != reqH) && win.GeomManager != nil {
		win.GeomManager.RequestProc(win)
	}
	tw.redisplay()
	return err
}

// Destroyed reports whether the widget has been destroyed.
func (w *TtkWidget) Destroyed() bool { return w.destroyed }

// MarkDestroyed records that the widget is being destroyed; a widget's
// Destroy calls it first and does nothing when it already was.
func (w *TtkWidget) MarkDestroyed() { w.destroyed = true }

// OptionFailed reports an option that could not be applied; the widget
// keeps its previous value. See widget.OptionErrors.
func (w *TtkWidget) OptionFailed(err error) {
	if w.Record(err) {
		return
	}
	path := ""
	if w.Win != nil {
		path = w.Win.PathName
	}
	widget.LogOptionError(w.App, path, err)
}

// Display renders the widget using double-buffered drawing.
func (w *TtkWidget) Display() {
	if w.destroyed || w.Layout == nil {
		return
	}
	win := w.Win
	if win.PlatformID == 0 {
		return
	}

	d := win.Display.Server
	gc := win.GC
	width := win.Width
	height := win.Height

	if width <= 0 || height <= 0 {
		return
	}

	pixDrawable := w.backBuffer(width, height)
	if pixDrawable == 0 {
		return
	}

	// Clear pixmap with background.
	bg := LookupColor(w.Context.Style, "-background", w.State, 0xd9d9d9)
	d.SetForeground(gc, bg)
	d.FillRectangle(pixDrawable, gc, 0, 0, uint(width), uint(height))

	// Layout and draw.
	bounds := Box{0, 0, width, height}
	w.Layout.Place(w.State, bounds)
	w.Layout.Draw(w.State, DrawArgs{Display: d, Drawable: pixDrawable, GC: gc})

	// Copy to window.
	d.CopyArea(pixDrawable, win.Drawable(), gc, 0, 0, uint(width), uint(height), 0, 0)
	d.Flush()
}

// backBuffer returns the widget's pixmap, made or remade at width x height
// (Tk_GetPixmap in the display procedures), or 0 when the server has none.
func (w *TtkWidget) backBuffer(width, height int) platform.DrawableID {
	win := w.Win
	d := win.Display.Server
	if w.pixmap == 0 || w.pixmapW != width || w.pixmapH != height {
		if w.pixmap != 0 {
			d.FreePixmap(w.pixmap)
		}
		w.pixmap = d.CreatePixmap(win.Drawable(), uint(width), uint(height), uint(win.Depth))
		w.pixmapW, w.pixmapH = width, height
	}
	if w.pixmap == 0 {
		return 0
	}
	return platform.PixmapDrawable(w.pixmap)
}

// ChangeState updates the widget state, redisplaying if changed.
func (w *TtkWidget) ChangeState(set, clearBits State) {
	old := w.State
	w.State = (w.State & ^clearBits) | set
	if w.State != old {
		w.redisplay()
	}
}

// RefreshTheme updates the widget to use the current global theme.
// It re-resolves the style, rebuilds the layout, and updates the window background.
// Callers should call Display() afterwards (the concrete widget's Display, not TtkWidget's).
func (w *TtkWidget) RefreshTheme() {
	theme := ThemeFor(w.App)
	if theme == nil {
		return
	}
	w.Theme = theme

	style := theme.ResolveStyle(w.StyleName)
	w.setStyle(style)
	style = w.Context.Style

	tmpl := theme.GetLayout(w.StyleName)
	if tmpl != nil {
		if w.LabelFactory != nil {
			w.Layout = newLayoutWithLabel(tmpl, theme, w.Context, style, w.LabelFactory)
		} else {
			w.Layout = NewLayout(tmpl, theme, w.Context, style)
		}
	} else {
		w.Layout = nil
	}

	// Update window background from new style.
	bg := LookupColor(style, "-background", 0, 0xd9d9d9)
	w.Win.SetBackgroundPixel(bg)
}

// Destroy frees resources and destroys the window.
func (w *TtkWidget) Destroy() {
	if w.destroyed {
		return
	}
	w.destroyed = true
	if w.pixmap != 0 {
		w.Win.Display.Server.FreePixmap(w.pixmap)
		w.pixmap = 0
	}
	window.DestroyWindow(w.Win)
}

// Window returns the underlying window.
func (w *TtkWidget) Window() *window.Window {
	return w.Win
}

// To be used by geometry managers as a geometry.Elementer.
func (w *TtkWidget) GeometryElements() []window.Windower {
	return []window.Windower{w}
}

// AppContext returns the application context, satisfying the widget.Caregiver interface.
func (w *TtkWidget) AppContext() widget.AppContext {
	return w.App
}

// redisplay draws with the concrete widget's DisplayFunc when it has one
// (widgets without a layout, e.g. progressbar), else the layout display.
// redisplay schedules one idle-time redraw, as TtkRedisplayWidget does, so
// the Expose, Configure and state changes of one event burst draw once.
func (w *TtkWidget) redisplay() {
	if w.needRedraw || w.destroyed {
		return
	}
	if w.App == nil {
		w.displayNow()
		return
	}
	w.needRedraw = true
	w.App.DoWhenIdle(func() {
		w.needRedraw = false
		if !w.destroyed {
			w.displayNow()
		}
	})
}

// displayNow draws with the concrete widget's Display.
func (w *TtkWidget) displayNow() {
	if w.DisplayFunc != nil {
		w.DisplayFunc()
		return
	}
	w.Display()
}

// bindTtkCommon binds common TTK events: Expose, Configure, Enter, Leave, Focus.
func bindTtkCommon(w *TtkWidget, app widget.AppContext) {
	win := w.Win

	// Expose.
	app.Dispatcher().Bind(win.PlatformID, event.ExposureMask, func(ev *event.Event) {
		if ev.ExposeCount > 0 {
			return
		}
		w.redisplay()
	})

	// Configure (resize).
	app.Dispatcher().Bind(win.PlatformID, event.StructureNotifyMask, func(ev *event.Event) {
		if ev.Type == event.ConfigureType {
			win.Width = ev.ConfigWidth
			win.Height = ev.ConfigHeight
			w.redisplay()
			win.NotifyConfigure()
		}
	})

	// FocusIn → +StateFocus.
	app.Dispatcher().Bind(win.PlatformID, event.FocusChangeMask, func(ev *event.Event) {
		switch ev.Type {
		case event.FocusInType:
			w.ChangeState(StateFocus, 0)
		case event.FocusOutType:
			w.ChangeState(0, StateFocus)
		}
	})
}

// bindTtkHover binds Enter/Leave events to set hover state.
// Only interactive widgets (buttons, scrollbars, etc.) should call this.
// Container widgets (frames, notebooks, etc.) should NOT have hover effects.
func bindTtkHover(w *TtkWidget, app widget.AppContext) {
	win := w.Win

	// Enter → +StateHover +StateActive.
	app.Dispatcher().Bind(win.PlatformID, event.EnterMask, func(ev *event.Event) {
		w.ChangeState(StateHover|StateActive, 0)
	})

	// Leave → -StateHover -StateActive -StatePressed.
	app.Dispatcher().Bind(win.PlatformID, event.LeaveMask, func(ev *event.Event) {
		w.ChangeState(0, StateHover|StateActive|StatePressed)
	})
}

// setStyle installs style for the widget, keeping widget-level options
// layered on top of it.
func (w *TtkWidget) setStyle(style *Style) {
	if w.widgetOpts != nil {
		w.widgetOpts.Parent = style
		w.Context.Style = w.widgetOpts
		return
	}
	w.Context.Style = style
}

// SetWidgetOption sets a widget-level element option such as "-padding",
// "-wraplength", "-justify" or "-anchor"; it takes precedence over the
// style, as Tk's widget options do: the widget's own value wins over the
// style's state map, which wins over the style's default. Call
// RequestSize afterwards.
func (w *TtkWidget) SetWidgetOption(name string, value any) {
	if w.Context == nil || w.Context.Style == nil {
		return
	}
	if w.widgetOpts == nil {
		w.widgetOpts = &Style{
			Name:        w.Context.Style.Name,
			Parent:      w.Context.Style,
			Defaults:    map[string]any{},
			Maps:        map[string]StateMap[any]{},
			widgetLevel: true,
		}
		w.Context.Style = w.widgetOpts
	}
	w.widgetOpts.Defaults[name] = value
}

// setStyleName sets the widget's style and remembers that the user chose
// it, so that a widget deriving its style from -orient keeps it.
func (w *TtkWidget) setStyleName(name string) {
	w.StyleName = name
	w.styleSet = true
}

// classForStyle derives the Tk widget class from a style name, e.g.
// "Vertical.TScrollbar" -> "TScrollbar". ttk::treeview's class is "Treeview".
func classForStyle(styleName string) string {
	parts := strings.Split(styleName, ".")
	class := parts[len(parts)-1]
	for _, p := range parts {
		if len(p) > 1 && p[0] == 'T' && p[1] >= 'A' && p[1] <= 'Z' {
			class = p
			break
		}
	}
	if class == "TTreeview" {
		return "Treeview"
	}
	return class
}

// sendVirtual queues <<name>> for the widget like Tk_SendVirtualEvent.
func (w *TtkWidget) sendVirtual(name string) {
	w.App.DoWhenIdle(func() {
		if !w.Destroyed() {
			w.generate(name)
		}
	})
}

// generate dispatches <<name>> now, like "event generate".
func (w *TtkWidget) generate(name string) {
	w.App.Dispatcher().Dispatch(&event.Event{Type: event.VirtualType, Window: w.Win.PlatformID, Name: name})
}
