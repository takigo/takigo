package ttk

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/takigo/takigo/draw"
	"github.com/takigo/takigo/event"
	"github.com/takigo/takigo/font"
	"github.com/takigo/takigo/geometry"
	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/screenunit"
	"github.com/takigo/takigo/widget"
	"github.com/takigo/takigo/window"
)

// notebookTab holds information about a single notebook tab.
type notebookTab struct {
	Text      string
	Window    *window.Window
	State     State   // tab-specific state (disabled, etc.)
	Padding   Padding // tab edge to label: tab border, -padding, focus ring
	PanePad   Padding // the tab's -padding option: space around the pane
	Underline int     // index of character to underline for keyboard shortcut; -1 = none
	Img       widget.WidgetImage
}

// tabImageGap separates a tab's image from its text.
const tabImageGap = 4

// labelSize is the size of the tab's image and text side by side.
func (t *notebookTab) labelSize(f font.Font) (w, h int) {
	if f != nil && t.Text != "" {
		w, h = f.MeasureString(t.Text), f.Metrics().Linespace()
	}
	if t.Img != nil {
		if w > 0 {
			w += tabImageGap
		}
		w += t.Img.Width()
		h = max(h, t.Img.Height())
	}
	return w, h
}

// NotebookTabChangedEvent is the virtual event a Notebook sends when another
// tab becomes the selected one, like Tk's.
const NotebookTabChangedEvent = "NotebookTabChanged"

// Notebook is a themed tabbed container widget.
type Notebook struct {
	TtkWidget
	tabs     []notebookTab
	selected int
	hoverTab int
	Font     font.Font

	// OnTabChanged is called after another tab became the selected one, with
	// its index or -1 when no tab is left. <<NotebookTabChanged>> follows.
	OnTabChanged func(index int)

	// Tab bar geometry.
	tabHeight int
	tabWidths []int
}

// NotebookOption configures a Notebook.
type NotebookOption func(*Notebook)

// NotebookStyle sets -style.
func NotebookStyle(name string) NotebookOption {
	return func(nb *Notebook) { nb.StyleName = name }
}

// NewNotebook creates a themed notebook widget.
func NewNotebook(parent widget.Caregiver, name string, opts ...NotebookOption) *Notebook {
	app := parent.AppContext()
	win := window.NewChildWindow(parent.Window(), name, 0, 0, 300, 200)
	window.MakeWindowExist(win)
	win.Flags |= window.FlagFocusable // ttk::takefocus accepts it

	nb := &Notebook{
		selected: -1,
		hoverTab: -1,
	}

	nb.Font, _ = app.FontRegistry().Get(font.TkDefaultFont)

	InitTtkWidget(&nb.TtkWidget, win, app, "TNotebook")
	nb.reconfigure = func() { _ = nb.Configure() }
	nb.DisplayFunc = nb.Display

	for _, opt := range opts {
		opt(nb)
	}
	if nb.StyleName != "TNotebook" {
		nb.RefreshTheme()
	}

	// Bind notebook-specific events.
	bindNotebook(nb, app)

	return nb
}

// Add appends a tab to the notebook.
func (nb *Notebook) Add(pane *window.Window, text string) {
	nb.insert(len(nb.tabs), pane, text)
}

// Insert puts a tab before the one at index, or last when index is beyond
// the tabs (Tk: $nb insert POS SUBWINDOW). A pane that has a tab already is
// moved and keeps its options; the selected tab stays selected.
func (nb *Notebook) Insert(index int, pane *window.Window, text string) {
	index = min(max(index, 0), len(nb.tabs))
	from := slices.IndexFunc(nb.tabs, func(t notebookTab) bool { return t.Window == pane })
	if from < 0 {
		nb.insert(index, pane, text)
		return
	}
	var current *window.Window
	if nb.selected >= 0 {
		current = nb.tabs[nb.selected].Window
	}
	tab := nb.tabs[from]
	tab.Text = text
	nb.tabs = slices.Delete(nb.tabs, from, from+1)
	nb.tabs = slices.Insert(nb.tabs, min(index, len(nb.tabs)), tab)
	nb.selected = slices.IndexFunc(nb.tabs, func(t notebookTab) bool { return t.Window == current })
	nb.computeTabGeometry()
	nb.updateReqSize()
	nb.Display()
}

// Forget removes the tab at index and unmaps its pane (Tk: $nb forget TAB).
func (nb *Notebook) Forget(index int) error {
	if index < 0 || index >= len(nb.tabs) {
		return fmt.Errorf("%w: %d", ErrNoTab, index)
	}
	pane := nb.tabs[index].Window
	pane.Display.Server.UnmapWindow(pane.PlatformID)
	window.MarkUnmapped(pane)
	pane.GeomManager = nil
	nb.removeTab(index)
	return nil
}

func (nb *Notebook) insert(index int, pane *window.Window, text string) {
	tab := notebookTab{
		Text:   text,
		Window: pane,
		// Default theme: TabElement border {1 1 1 0}, TNotebook.Tab
		// -padding {3p 1.5p}, and a 1px focus ring around the label.
		Padding:   Padding{Left: 1 + 4 + 1, Top: 1 + 2 + 1, Right: 1 + 4 + 1, Bottom: 0 + 2 + 1},
		Underline: -1,
	}
	nb.tabs = slices.Insert(nb.tabs, index, tab)
	if nb.selected >= index {
		nb.selected++
	}
	// The notebook manages its panes (ttkNotebook.c is a Ttk_Manager): a
	// pane's size requests reach it, and a pane destroyed or taken over by
	// another manager leaves its tab.
	geometry.ManageGeometry(pane, &nbGeomMgr{nb})
	nb.computeTabGeometry()
	nb.updateReqSize()

	// If this is the first tab, select it.
	if nb.selected < 0 {
		nb.Select(index)
	} else {
		// Unmap the new pane (not selected).
		pane.Display.Server.UnmapWindow(pane.PlatformID)
		window.MarkUnmapped(pane)
		nb.Display()
	}
}

// nbGeomMgr is the geometry manager of a notebook's panes.
type nbGeomMgr struct{ nb *Notebook }

func (m *nbGeomMgr) Name() string { return "notebook" }

// RequestProc resizes the notebook for a pane's new request and lays the
// selected pane out again.
func (m *nbGeomMgr) RequestProc(content *window.Window) {
	nb := m.nb
	nb.updateReqSize()
	if nb.selected >= 0 && nb.selected < len(nb.tabs) && nb.tabs[nb.selected].Window == content {
		nb.layoutPane(nb.tabs[nb.selected])
	}
}

// LostContentProc removes the pane's tab (Ttk_ManagerLostContent →
// NotebookRemoveTab).
func (m *nbGeomMgr) LostContentProc(content *window.Window) {
	nb := m.nb
	i := slices.IndexFunc(nb.tabs, func(t notebookTab) bool { return t.Window == content })
	if i >= 0 {
		nb.removeTab(i)
	}
}

func (nb *Notebook) removeTab(i int) {
	nb.tabs = slices.Delete(nb.tabs, i, i+1)
	if nb.Destroyed() {
		return
	}
	switch {
	case len(nb.tabs) == 0:
		nb.selected = -1
		nb.tabChanged()
	case i < nb.selected:
		nb.selected--
	case i == nb.selected:
		nb.selected = -1
		nb.Select(min(i, len(nb.tabs)-1))
	}
	nb.computeTabGeometry()
	nb.updateReqSize()
	nb.Display()
}

// updateReqSize computes the notebook's requested size from the maximum
// pane content size plus the tab bar height and content border.
// This mirrors Tk's NotebookSize in ttkNotebook.c.
func (nb *Notebook) updateReqSize() {
	bw := nbClientBorder
	maxW, maxH := 0, 0
	for _, tab := range nb.tabs {
		pw := tab.Window.ReqWidth + tab.PanePad.Width()
		ph := tab.Window.ReqHeight + tab.PanePad.Height()
		if pw > maxW {
			maxW = pw
		}
		if ph > maxH {
			maxH = ph
		}
	}
	reqW := maxW + 2*bw
	reqH := maxH + nb.tabHeight + 2*bw
	if reqW != nb.Win.ReqWidth || reqH != nb.Win.ReqHeight {
		nb.Win.ReqWidth = reqW
		nb.Win.ReqHeight = reqH
		// Notify the parent geometry manager so it can re-layout.
		if nb.Win.GeomManager != nil {
			nb.Win.GeomManager.RequestProc(nb.Win)
		}
	}
}

// Select makes the tab at index visible.
func (nb *Notebook) Select(index int) {
	if index < 0 || index >= len(nb.tabs) {
		return
	}
	changed := nb.selected != index
	nb.selected = index

	// Map selected pane, unmap others.
	for i, tab := range nb.tabs {
		if i == index {
			nb.layoutPane(tab)
			window.SyncBackground(tab.Window)
			tab.Window.Display.Server.MapWindow(tab.Window.PlatformID)
			window.MarkMapped(tab.Window)
		} else {
			tab.Window.Display.Server.UnmapWindow(tab.Window.PlatformID)
			window.MarkUnmapped(tab.Window)
		}
	}

	nb.Display()
	if changed {
		nb.tabChanged()
	}
}

func (nb *Notebook) tabChanged() {
	if nb.OnTabChanged != nil {
		nb.OnTabChanged(nb.selected)
	}
	if nb.Destroyed() {
		return
	}
	nb.sendVirtual(NotebookTabChangedEvent)
}

// nbClientBorder is the default theme's Notebook.client border width.
const nbClientBorder = 1

// Configure sets options after creation.
func (nb *Notebook) Configure(opts ...NotebookOption) error {
	return configure(&nb.TtkWidget, nb, opts, nil, func() {
		nb.computeTabGeometry()
		nb.updateReqSize()
	})
}

// ErrNoTab is wrapped by the error TabConfigure returns for a tab index
// the notebook does not have.
var ErrNoTab = errors.New("ttk: no such notebook tab")

// TabOption configures one tab of a notebook (Tk: $nb tab INDEX -option).
type TabOption func(*notebookTab)

// TabText sets the tab's -text.
func TabText(s string) TabOption { return func(t *notebookTab) { t.Text = s } }

// TabState sets the tab's -state; StateDisabled keeps it from being
// selected.
func TabState(s State) TabOption { return func(t *notebookTab) { t.State = s } }

// TabImage sets the tab's -image, shown left of its text; nil for none.
func TabImage(img widget.WidgetImage) TabOption { return func(t *notebookTab) { t.Img = img } }

// TabUnderline sets the tab's -underline: the index of the character
// underlined in its label, which Alt+letter selects; -1 for none.
func TabUnderline(i int) TabOption { return func(t *notebookTab) { t.Underline = i } }

// TabPadding sets the tab's -padding: extra space between the notebook's
// client area and the pane.
func TabPadding(p Padding) TabOption { return func(t *notebookTab) { t.PanePad = p } }

// TabConfigure applies opts to the tab at index and re-lays the notebook
// out (Tk: $nb tab INDEX -option value ...).
func (nb *Notebook) TabConfigure(index int, opts ...TabOption) error {
	if index < 0 || index >= len(nb.tabs) {
		return fmt.Errorf("%w: %d", ErrNoTab, index)
	}
	for _, opt := range opts {
		opt(&nb.tabs[index])
	}
	nb.computeTabGeometry()
	nb.updateReqSize()
	if index == nb.selected {
		nb.layoutPane(nb.tabs[index])
	}
	nb.Display()
	return nil
}

// SetPanePadding sets a tab's -padding from a Tk padding spec such as
// "1.5p" (TabPadding takes a Padding). A bad spec is an error wrapping
// screenunit.ErrBadDistance and changes nothing.
func (nb *Notebook) SetPanePadding(index int, spec string) error {
	pad, err := ParsePadding(spec)
	if err != nil {
		return err
	}
	return nb.TabConfigure(index, TabPadding(pad))
}

// TabCount returns the number of tabs.
func (nb *Notebook) TabCount() int {
	return len(nb.tabs)
}

// SetTabUnderline sets the character index to underline in the tab label at the
// given notebook tab index. Pass -1 to clear the underline. The underlined
// character acts as an Alt+letter keyboard shortcut to select the tab.
func (nb *Notebook) SetTabUnderline(tabIndex, charIndex int) {
	_ = nb.TabConfigure(tabIndex, TabUnderline(charIndex))
}

// SetTabState sets the state flags on the tab at the given index.
// Use StateDisabled to prevent tab selection.
func (nb *Notebook) SetTabState(index int, state State) {
	_ = nb.TabConfigure(index, TabState(state))
}

// Selected returns the index of the selected tab.
func (nb *Notebook) Selected() int {
	return nb.selected
}

func (nb *Notebook) computeTabGeometry() {
	nb.tabWidths = make([]int, len(nb.tabs))
	maxH := 0

	for i, tab := range nb.tabs {
		tw, th := tab.labelSize(nb.Font)
		nb.tabWidths[i] = tw + tab.Padding.Width()
		h := th + tab.Padding.Height()
		if h > maxH {
			maxH = h
		}
	}
	nb.tabHeight = maxH
}

// layoutPane positions the pane window in the content area.
func (nb *Notebook) layoutPane(tab notebookTab) {
	pane := tab.Window
	win := nb.Win
	bw := nbClientBorder
	x := bw + tab.PanePad.Left
	y := nb.tabHeight + bw + tab.PanePad.Top
	w := win.Width - 2*bw - tab.PanePad.Width()
	h := win.Height - nb.tabHeight - 2*bw - tab.PanePad.Height()
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	pane.Display.Server.MoveResizeWindow(pane.PlatformID, x, y, uint(w), uint(h))
	pane.X, pane.Y = x, y
	pane.Width = w
	pane.Height = h
}

// Display draws the notebook.
func (nb *Notebook) Display() {
	if nb.Destroyed() {
		return
	}
	win := nb.Win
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

	pixDrawable := nb.backBuffer(width, height)
	if pixDrawable == 0 {
		return
	}

	bg := LookupColor(nb.Context.Style, "-background", 0, 0xd9d9d9)
	d.SetForeground(gc, bg)
	d.FillRectangle(pixDrawable, gc, 0, 0, uint(width), uint(height))

	border := draw.NewBorderFromPixel(bg)

	tabStyle := nb.Theme.ResolveStyle("TNotebook.Tab")
	idleBg := LookupColor(tabStyle, "-tabbackground", 0, 0xc3c3c3)
	hoverBg := LookupColor(tabStyle, "-tabbackground", StateActive, idleBg)

	// Draw tabs.
	tabX := 0 // default theme: no -tabmargins, no -expand (ttkNotebook.c)
	for i, tab := range nb.tabs {
		tw := nb.tabWidths[i]
		th := nb.tabHeight
		isSelected := i == nb.selected
		isHover := i == nb.hoverTab && !isSelected

		// TNotebook.Tab -background: -darker, the frame colour when selected.
		tabBg := idleBg
		switch {
		case isSelected:
			tabBg = bg
		case isHover:
			tabBg = hoverBg
		}

		tabY, tabH := 0, th

		// TabElementDraw (ttkElements.c), tabs on the north side: a polygon
		// with cut corners, a selected tab reaching 1px over the client
		// border, 3D edges, and the -highlightcolor stripe when selected.
		b := Box{tabX, tabY, tw, tabH}
		if isSelected {
			b.Height++
		}
		cut := int(math.Round(2 * float64(screenunit.ScalingPct()) / 100))
		pts := []platform.Point{
			{X: int32(b.X), Y: int32(b.Y + b.Height - 1)},
			{X: int32(b.X), Y: int32(b.Y + cut)},
			{X: int32(b.X + cut), Y: int32(b.Y)},
			{X: int32(b.X + b.Width - 1 - cut), Y: int32(b.Y)},
			{X: int32(b.X + b.Width - 1), Y: int32(b.Y + cut)},
			{X: int32(b.X + b.Width - 1), Y: int32(b.Y + b.Height)},
		}
		tb := draw.NewBorderFromPixel(tabBg)
		d.SetForeground(gc, tabBg)
		d.FillPolygon(pixDrawable, gc, pts, 2, 0)
		pts[5].Y--
		d.SetForeground(gc, tb.LightPixel)
		d.DrawLines(pixDrawable, gc, pts[:4], 0)
		d.SetForeground(gc, tb.DarkPixel)
		d.DrawLines(pixDrawable, gc, pts[3:], 0)
		if isSelected && b.Width >= 2*cut {
			d.SetForeground(gc, LookupColor(nb.Context.Style, "-selectbackground", 0, 0x4a6984))
			d.FillRectangle(pixDrawable, gc, b.X+cut, b.Y, uint(b.Width-2*cut), uint(cut))
		}

		labelW, labelH := tab.labelSize(nb.Font)
		labelX := tabX + (tw-labelW)/2
		if tab.Img != nil {
			iw, ih := tab.Img.Width(), tab.Img.Height()
			tab.Img.Draw(d, pixDrawable, gc, win.Depth, 0, 0, iw, ih,
				labelX, tab.Padding.Top+(labelH-ih)/2, tabBg)
			labelX += iw + tabImageGap
		}

		// Tab text.
		if nb.Font != nil && tab.Text != "" {
			tabState := nb.State | tab.State
			fgPixel := LookupColor(nb.Context.Style, "-foreground", tabState, 0x000000)
			textX := labelX
			m := nb.Font.Metrics()
			// Notebook.label is packed top inside the tab's border, padding
			// and focus, at the same place whether or not the tab is selected.
			textY := tab.Padding.Top + (labelH-m.Linespace())/2 + m.Ascent

			if df, ok := nb.Font.(platform.DrawableFont); ok {
				drawString(df, pixDrawable, textX, textY, tab.Text, fgPixel)
			}

			// Underline a specific character for Alt+letter keyboard shortcut.
			runes := []rune(tab.Text)
			if tab.Underline >= 0 && tab.Underline < len(runes) {
				underX := textX + nb.Font.MeasureString(string(runes[:tab.Underline]))
				underW := nb.Font.MeasureString(string(runes[tab.Underline : tab.Underline+1]))
				pos, h := font.Underline(nb.Font) // Tk_UnderlineTextLayout
				d.SetForeground(gc, fgPixel)
				d.FillRectangle(pixDrawable, gc, underX, textY+pos, uint(underW), uint(h))
			}
		}

		tabX += tw
	}

	// Content area border.
	contentY := nb.tabHeight
	contentH := height - contentY
	if contentH > 0 {
		// Draw raised border around content area.
		d.SetForeground(gc, border.LightPixel)
		// Left.
		d.DrawLine(pixDrawable, gc, 0, contentY, 0, height-1)
		// Top — but skip the selected tab area.
		if nb.selected >= 0 {
			selLeft := 2
			for i := 0; i < nb.selected; i++ {
				selLeft += nb.tabWidths[i]
			}
			selRight := selLeft + nb.tabWidths[nb.selected]
			// Left part of top.
			if selLeft > 0 {
				d.DrawLine(pixDrawable, gc, 0, contentY, selLeft, contentY)
			}
			// Right part of top.
			if selRight < width {
				d.DrawLine(pixDrawable, gc, selRight-1, contentY, width-1, contentY)
			}
		} else {
			d.DrawLine(pixDrawable, gc, 0, contentY, width-1, contentY)
		}

		d.SetForeground(gc, border.DarkPixel)
		// Bottom.
		d.DrawLine(pixDrawable, gc, 0, height-1, width-1, height-1)
		// Right.
		d.DrawLine(pixDrawable, gc, width-1, contentY, width-1, height-1)
	}

	// Copy to window.
	d.CopyArea(pixDrawable, win.Drawable(), gc, 0, 0, uint(width), uint(height), 0, 0)
	d.Flush()

	// Re-layout selected pane.
	if nb.selected >= 0 && nb.selected < len(nb.tabs) {
		nb.layoutPane(nb.tabs[nb.selected])
	}
}

// IndexAt returns the index of the tab at a place in the notebook, and false
// where there is none, like "index @x,y".
func (nb *Notebook) IndexAt(x, y int) (int, bool) {
	i := nb.hitTestTab(x, y)
	return i, i >= 0
}

// hitTestTab returns the tab index at the given position, or -1.
func (nb *Notebook) hitTestTab(x, y int) int {
	if y >= nb.tabHeight {
		return -1
	}
	tabX := 0
	for i := range nb.tabs {
		tw := nb.tabWidths[i]
		if x >= tabX && x < tabX+tw {
			return i
		}
		tabX += tw
	}
	return -1
}

func bindNotebook(nb *Notebook, app widget.AppContext) {
	win := nb.Win

	// Button1 on tab → select + take focus (enables Ctrl+Tab traversal).
	app.Dispatcher().Bind(win.PlatformID, event.ButtonPressMask, func(ev *event.Event) {
		if ev.Button == 1 {
			idx := nb.hitTestTab(ev.X, ev.Y)
			if idx >= 0 && nb.tabs[idx].State&StateDisabled == 0 {
				nb.Select(idx)
				widget.Focus(nb.App, win)
			}
		}
	})

	// Motion for tab hover (skip disabled tabs).
	app.Dispatcher().Bind(win.PlatformID, event.MotionMask, func(ev *event.Event) {
		idx := nb.hitTestTab(ev.X, ev.Y)
		if idx >= 0 && nb.tabs[idx].State&StateDisabled != 0 {
			idx = -1
		}
		if idx != nb.hoverTab {
			nb.hoverTab = idx
			nb.Display()
		}
	})

	// Leave → clear hover.
	app.Dispatcher().Bind(win.PlatformID, event.LeaveMask, func(ev *event.Event) {
		if nb.hoverTab >= 0 {
			nb.hoverTab = -1
			nb.Display()
		}
	})

	// Ctrl+Tab, Right → next tab; Ctrl+Shift+Tab, Left → previous tab.
	// Alt+letter → select tab with matching underline character.
	// Matches ttk::notebook::enableTraversal behavior.
	app.Dispatcher().Bind(win.PlatformID, event.KeyPressMask, func(ev *event.Event) {
		// Alt+letter shortcut: switch to tab whose underline character matches.
		if ev.State&platform.Mod1Mask != 0 && ev.KeySym >= 'a' && ev.KeySym <= 'z' {
			pressedRune := rune(ev.KeySym)
			for i, tab := range nb.tabs {
				if tab.Underline < 0 || tab.State&StateDisabled != 0 {
					continue
				}
				runes := []rune(tab.Text)
				if tab.Underline < len(runes) {
					tabRune := runes[tab.Underline]
					if tabRune >= 'A' && tabRune <= 'Z' {
						tabRune += 32 // toLower
					}
					if tabRune == pressedRune {
						nb.Select(i)
						return
					}
				}
			}
		}

		switch {
		case ev.KeySym == platform.XK_Tab && ev.State&platform.ControlMask != 0:
			nb.cycle(ev.State&platform.ShiftMask == 0)
		case ev.State&(platform.ControlMask|platform.Mod1Mask) != 0:
		case ev.KeySym == platform.XK_Left:
			nb.cycle(false)
		case ev.KeySym == platform.XK_Right:
			nb.cycle(true)
		}
	})
}

// cycle selects the next or the previous enabled tab, around the ends
// (ttk::notebook::CycleTab).
func (nb *Notebook) cycle(forward bool) {
	n, step := len(nb.tabs), 1
	if !forward {
		step = -1
	}
	for i, next := 1, nb.Selected(); i < n; i++ {
		next = (next + step + n) % n
		if nb.tabs[next].State&StateDisabled == 0 {
			nb.Select(next)
			return
		}
	}
}
