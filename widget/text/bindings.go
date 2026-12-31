package text

import (
	"fmt"
	"runtime"

	"github.com/takigo/takigo/event"
	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/widget"
)

// bindText registers all event handlers for the text widget.
func bindText(t *TextWidget, app widget.AppContext) {
	w := t.Win

	// Expose.
	app.Dispatcher().Bind(w.PlatformID, event.ExposureMask, t.handleExpose)

	// Configure (resize).
	app.Dispatcher().Bind(w.PlatformID, event.StructureNotifyMask, t.handleConfigure)

	// Focus.
	app.Dispatcher().Bind(w.PlatformID, event.FocusChangeMask, t.handleFocus)

	// Mouse: click to position cursor.
	app.Dispatcher().Bind(w.PlatformID, event.MouseWheelMask, t.handleWheel)

	app.Dispatcher().Bind(w.PlatformID, event.ButtonPressMask, t.handleButtonPress)
	app.Dispatcher().Bind(w.PlatformID, event.ButtonReleaseMask, t.handleButtonRelease)

	// Mouse: drag to select.
	app.Dispatcher().Bind(w.PlatformID, event.MotionMask, t.handleMotion)

	// Leave: clear tag hover state.
	app.Dispatcher().Bind(w.PlatformID, event.LeaveMask, t.handleLeave)

	// Keyboard.
	app.Dispatcher().Bind(w.PlatformID, event.KeyPressMask, t.handleKeyPress)
	app.Dispatcher().Bind(w.PlatformID, event.VirtualMask, t.handleVirtual)
}

// handleWheel scrolls by pixels, both ways, as text.tcl's MouseWheel
// bindings do (tk::MouseWheel ... pixels), so a tall image or block goes
// by at the same speed as text.
func (t *TextWidget) handleWheel(ev *event.Event) {
	if ev.Type != event.MouseWheelType {
		return
	}
	n := t.wheel.Units(ev.Delta, t.wheelPixels())
	if n == 0 {
		return
	}
	if ev.State&platform.ShiftMask != 0 {
		t.XView(t.xOffset + n)
		return
	}
	t.YViewScrollPixels(n)
}

// handleVirtual handles the input method's virtual events like the Text
// bindings in library/text.tcl: the text being composed is inserted as
// usual and underlined with the IMEmarkedtext tag, and deleted when the
// input method replaces it.
func (t *TextWidget) handleVirtual(ev *event.Event) {
	if t.readOnly {
		return
	}
	insert := t.doc.Marks["insert"].Pos
	switch ev.Name {
	case event.IMEStart:
		t.imeMark = insert
	case event.IMEEnd:
		t.TagAdd("IMEmarkedtext", indexString(t.imeMark), "insert")
		t.TagConfigure("IMEmarkedtext", TagUnderline(true))
	case event.IMEClear:
		t.Delete(indexString(t.imeMark), "insert")
		t.seeInsert()
	case event.AccentBackspace:
		t.Delete(indexString(Backward(insert, 1, t.doc)), "insert")
		t.seeInsert()
	}
}

func indexString(i Index) string { return fmt.Sprintf("%d.%d", i.Line, i.Char) }

// handleExpose handles Exposure events.
func (t *TextWidget) handleExpose(ev *event.Event) {
	if ev.ExposeCount > 0 {
		return
	}
	t.Display()
}

// handleConfigure handles ConfigureNotify (resize) events.
func (t *TextWidget) handleConfigure(ev *event.Event) {
	if ev.Type == event.ConfigureType {
		t.inset = t.BorderWidth + t.HighlightWidth
		t.clampScrollPosition() // a higher window may have room below the end
		t.notifyYScrollbar()
		t.Display()
		t.Win.NotifyConfigure()
	}
}

// handleFocus handles FocusIn/FocusOut events.
func (t *TextWidget) handleFocus(ev *event.Event) {
	switch ev.Type {
	case event.FocusInType:
		t.hasFocus = true
		t.cursorOn = true
		t.blink.Start()
		t.Display()
	case event.FocusOutType:
		t.hasFocus = false
		t.blink.Stop()
		t.Display()
	}
}

// handleButtonPress handles mouse button press events.
func (t *TextWidget) handleButtonPress(ev *event.Event) {
	if ev.Type != event.ButtonPressType {
		return
	}
	count := t.clicks.count(ev)
	if len(t.tagBindings) > 0 && ev.Button >= 1 && ev.Button <= 9 {
		// Tag bindings run before the class bindings change the selection,
		// with "current" on the character under the pointer.
		idx := t.pointedIndex(ev.X, ev.Y)
		t.doc.MarkSet("current", idx)
		t.fireTagClick(idx, int(ev.Button), count)
	}
	if ev.Button == 1 {
		widget.Focus(t.App, t.Win)
		idx := t.indexFromPixel(ev.X, ev.Y)
		t.lastDragIdx = idx
		t.selMode = selectMode(min(count, 3))
		switch {
		case ev.State&platform.ShiftMask != 0:
			t.resetAnchor(idx)
			t.selectTo(idx)
		case count > 1:
			t.selectTo(idx)
			if sel := t.doc.TagRangesFor("sel"); len(sel) > 0 {
				t.doc.MarkSet("insert", sel[0].Start)
			}
		default:
			t.clearSelection()
			t.doc.MarkSet("insert", idx)
			t.selAnchor = idx
		}
		t.undoStack.autoSeparator()
		t.Display()
	}
}

// handleButtonRelease fires the tags' <ButtonRelease-N> bindings.
func (t *TextWidget) handleButtonRelease(ev *event.Event) {
	t.stopAutoScan()
	if ev.Type != event.ButtonReleaseType || len(t.tagBindings) == 0 || ev.Button < 1 || ev.Button > 9 {
		return
	}
	idx := t.pointedIndex(ev.X, ev.Y)
	t.doc.MarkSet("current", idx)
	t.fireTagEvent(idx, fmt.Sprintf("<ButtonRelease-%d>", ev.Button))
}

// handleMotion handles mouse motion events (drag to select, tag hover).
func (t *TextWidget) handleMotion(ev *event.Event) {
	if ev.Type != event.MotionType {
		return
	}
	if len(t.tagBindings) > 0 || t.hasTagCursors() {
		// TkTextPickCurrent: "current" follows the pointer while no
		// button is down.
		idx := t.pointedIndex(ev.X, ev.Y)
		if ev.State&platform.Button1Mask == 0 {
			t.doc.MarkSet("current", idx)
		}
		t.updateTagHover(t.tagsAtIndex(idx))
		t.fireTagEvent(idx, "<Motion>")
	}
	if ev.State&platform.Button1Mask != 0 {
		idx := t.indexFromPixel(ev.X, ev.Y)
		t.autoScan(ev.X, ev.Y)
		if idx == t.lastDragIdx {
			return
		}
		t.lastDragIdx = idx
		t.selectTo(idx)
	}
}

// handleLeave handles Leave events (clear tag hover).
func (t *TextWidget) handleLeave(ev *event.Event) {
	if len(t.tagBindings) > 0 || t.tagCursorSet {
		t.updateTagHover(make(map[string]bool))
	}
}

// handleKeyPress handles keyboard events.
func (t *TextWidget) handleKeyPress(ev *event.Event) {
	shift := ev.State&platform.ShiftMask != 0
	ctrl := ev.State&(platform.ControlMask|platform.CommandMask) != 0

	switch ev.KeySym {
	case platform.XK_Left:
		if ctrl {
			newPos := WordStart(t.doc.Marks["insert"].Pos, t.doc)
			moveCursor(t, newPos, shift)
		} else {
			pos := t.doc.Marks["insert"].Pos
			moveCursor(t, Backward(pos, 1, t.doc), shift)
		}

	case platform.XK_Right:
		if ctrl {
			newPos := WordEnd(t.doc.Marks["insert"].Pos, t.doc)
			moveCursor(t, newPos, shift)
		} else {
			pos := t.doc.Marks["insert"].Pos
			moveCursor(t, Forward(pos, 1, t.doc), shift)
		}

	case platform.XK_Up:
		moveCursor(t, t.upDownLine(-1), shift)

	case platform.XK_Down:
		moveCursor(t, t.upDownLine(1), shift)

	case platform.XK_Home:
		if ctrl {
			moveCursor(t, Index{1, 0}, shift)
		} else {
			pos := t.doc.Marks["insert"].Pos
			moveCursor(t, LineStart(pos.Line), shift)
		}

	case platform.XK_End:
		if ctrl {
			moveCursor(t, t.doc.EndIndex(), shift)
		} else {
			pos := t.doc.Marks["insert"].Pos
			moveCursor(t, LineEnd(pos.Line, t.doc), shift)
		}

	case platform.XK_Prior: // PageUp
		visLines := max((t.Win.Height-2*t.insetY)/t.lineHeight(), 1)
		pos := t.doc.Marks["insert"].Pos
		for range visLines {
			pos = UpLine(pos, t.doc)
		}
		moveCursor(t, pos, shift)
		t.scrollByDisplayLines(-visLines)
		t.clampScrollPosition()
		t.notifyYScrollbar()

	case platform.XK_Next: // PageDown
		visLines := max((t.Win.Height-2*t.insetY)/t.lineHeight(), 1)
		pos := t.doc.Marks["insert"].Pos
		for range visLines {
			pos = DownLine(pos, t.doc)
		}
		moveCursor(t, pos, shift)
		t.scrollByDisplayLines(visLines)
		t.clampScrollPosition()
		t.notifyYScrollbar()

	case platform.XK_Return:
		if t.readOnly {
			return
		}
		t.undoStack.autoSeparator()
		t.deleteSelection()
		insertAt := t.doc.Marks["insert"].Pos
		endIdx := t.doc.Insert(insertAt, "\n")
		if t.undoEnabled {
			t.undoStack.RecordInsert(insertAt, endIdx, "\n")
		}
		t.doc.MarkSet("insert", endIdx)
		t.seeInsert()
		t.notifyYScrollbar()
		t.Display()

	case platform.XK_BackSpace:
		if t.readOnly {
			return
		}
		if t.deleteSelection() {
			t.seeInsert()
			t.notifyYScrollbar()
			t.Display()
		} else {
			pos := t.doc.Marks["insert"].Pos
			if pos.Line > 1 || pos.Char > 0 {
				prevPos := Backward(pos, 1, t.doc)
				text := t.doc.Get(prevPos, pos)
				t.doc.Delete(prevPos, pos)
				if t.undoEnabled {
					t.undoStack.RecordDelete(prevPos, pos, text)
				}
				t.doc.MarkSet("insert", prevPos)
				t.seeInsert()
				t.notifyYScrollbar()
				t.Display()
			}
		}

	case platform.XK_Insert:
		// Ctrl+Insert: copy; Shift+Insert: paste.
		if ctrl {
			if sel := t.SelectedText(); sel != "" {
				t.App.Clipboard().Set(t.Win.PlatformID, sel, ev.Time)
			}
		} else if shift {
			if t.readOnly {
				return
			}
			t.App.Clipboard().Get(t.Win.PlatformID, ev.Time, func(text string) {
				if text == "" {
					return
				}
				t.undoStack.autoSeparator()
				t.deleteSelection()
				insertAt := t.doc.Marks["insert"].Pos
				endIdx := t.doc.Insert(insertAt, text)
				if t.undoEnabled {
					t.undoStack.RecordInsert(insertAt, endIdx, text)
				}
				t.doc.MarkSet("insert", endIdx)
				t.seeInsert()
				t.notifyYScrollbar()
				t.Display()
			})
		}

	case platform.XK_Delete:
		// Shift+Delete: cut selection.
		if shift && !t.readOnly {
			if sel := t.SelectedText(); sel != "" {
				t.App.Clipboard().Set(t.Win.PlatformID, sel, ev.Time)
				t.deleteSelection()
				t.seeInsert()
				t.notifyYScrollbar()
				t.Display()
			}
			return
		}
		if t.readOnly {
			return
		}
		if t.deleteSelection() {
			t.seeInsert()
			t.notifyYScrollbar()
			t.Display()
		} else {
			pos := t.doc.Marks["insert"].Pos
			endPos := t.doc.EndIndex()
			if Compare(pos, endPos) < 0 {
				nextPos := Forward(pos, 1, t.doc)
				text := t.doc.Get(pos, nextPos)
				t.doc.Delete(pos, nextPos)
				if t.undoEnabled {
					t.undoStack.RecordDelete(pos, nextPos, text)
				}
				t.seeInsert()
				t.notifyYScrollbar()
				t.Display()
			}
		}

	case platform.XK_Tab:
		if t.readOnly {
			return
		}
		ev.Handled = true // text.tcl's <Tab> ends in break: no traversal
		t.deleteSelection()
		// text.tcl binds <Tab> to insert a real tab character.
		insertAt := t.doc.Marks["insert"].Pos
		tabStr := "\t"
		endIdx := t.doc.Insert(insertAt, tabStr)
		if t.undoEnabled {
			t.undoStack.RecordInsert(insertAt, endIdx, tabStr)
		}
		t.doc.MarkSet("insert", endIdx)
		t.seeInsert()
		t.Display()

	default:
		if ctrl {
			handleCtrlKey(t, ev)
			return
		}
		if t.readOnly {
			return
		}
		// <Alt-Key> inserts nothing (text.tcl), so Alt+letter reaches the
		// menubar mnemonics; Option on macOS composes text.
		if ev.State&platform.Mod1Mask != 0 && runtime.GOOS != "darwin" {
			return
		}
		// Insert printable characters.
		insertStr := ev.Str
		if insertStr == "" {
			if r := platform.KeySymToRune(ev.KeySym); r > 0 {
				insertStr = string(r)
			}
		}
		if insertStr != "" && len(insertStr) > 0 && insertStr[0] >= 32 {
			t.deleteSelection()
			insertAt := t.doc.Marks["insert"].Pos
			endIdx := t.doc.Insert(insertAt, insertStr)
			if t.undoEnabled {
				t.undoStack.RecordInsert(insertAt, endIdx, insertStr)
			}
			t.doc.MarkSet("insert", endIdx)
			t.seeInsert()
			t.notifyYScrollbar()
			t.Display()
			if ev.State&platform.Mod1Mask != 0 && runtime.GOOS == "darwin" {
				ev.Handled = true // the Option character is text, not a mnemonic
			}
		}
	}
}

// upDownLine ports tk::TextUpDownLine: the index n display lines from the
// insert cursor. A row of moves keeps the x position it started from, past
// lines too short for it.
func (t *TextWidget) upDownLine(n int) Index {
	i := t.doc.Marks["insert"].Pos
	if t.upDownPrev != i {
		t.upDownOrig = i
	}
	orig := Clamp(t.upDownOrig, t.doc)
	_, k := t.displayLineAt(i)
	_, k0 := t.displayLineAt(orig)
	lines := t.computeDisplayLinesBefore(i.Line, k) - t.computeDisplayLinesBefore(orig.Line, k0)
	pos := t.moveDisplayLines(orig, lines+n)
	t.upDownPrev = pos
	if pos == t.displayLineStart(i) || pos == t.displayLineEnd(t.doc.EndIndex()) {
		t.upDownOrig = pos
	}
	return pos
}

// moveCursor moves the insert cursor, optionally extending selection.
func moveCursor(t *TextWidget, newPos Index, shift bool) {
	newPos = Clamp(newPos, t.doc)

	if shift {
		insert := t.doc.Marks["insert"].Pos
		if sel := t.doc.TagRangesFor("sel"); len(sel) == 0 {
			t.selAnchor = insert
		} else if first, last := sel[0].Start, sel[len(sel)-1].End; insert == first {
			// The program may have made the selection: its other end stays.
			t.selAnchor = last
		} else if insert == last {
			t.selAnchor = first
		}
		t.updateSelection(newPos)
	} else {
		t.clearSelection()
	}

	t.doc.MarkSet("insert", newPos)
	t.seeInsert()
	t.Display()
}

// handleCtrlKey handles Ctrl key combinations.
func handleCtrlKey(t *TextWidget, ev *event.Event) {
	switch ev.KeySym {
	// --- Navigation (work in read-only mode too) ---
	case platform.XK_a: // Ctrl+A: move to line start (Emacs)
		pos := t.doc.Marks["insert"].Pos
		moveCursor(t, LineStart(pos.Line), ev.State&platform.ShiftMask != 0)
	case platform.XK_e: // Ctrl+E: move to line end (Emacs)
		pos := t.doc.Marks["insert"].Pos
		moveCursor(t, LineEnd(pos.Line, t.doc), ev.State&platform.ShiftMask != 0)
	case platform.XK_b: // Ctrl+B: move back one char (Emacs)
		pos := t.doc.Marks["insert"].Pos
		moveCursor(t, Backward(pos, 1, t.doc), ev.State&platform.ShiftMask != 0)
	case platform.XK_f: // Ctrl+F: move forward one char (Emacs)
		pos := t.doc.Marks["insert"].Pos
		moveCursor(t, Forward(pos, 1, t.doc), ev.State&platform.ShiftMask != 0)
	case platform.XK_p: // Ctrl+P: move up one line (Emacs)
		moveCursor(t, t.upDownLine(-1), ev.State&platform.ShiftMask != 0)
	case platform.XK_n: // Ctrl+N: move down one line (Emacs)
		moveCursor(t, t.upDownLine(1), ev.State&platform.ShiftMask != 0)

	// --- Clipboard (work in read-only mode for copy) ---
	case platform.XK_c: // Ctrl+C: copy selection
		if sel := t.SelectedText(); sel != "" {
			t.App.Clipboard().Set(t.Win.PlatformID, sel, ev.Time)
		}
	case platform.XK_x: // Ctrl+X: cut selection
		if t.readOnly {
			return
		}
		if sel := t.SelectedText(); sel != "" {
			t.App.Clipboard().Set(t.Win.PlatformID, sel, ev.Time)
			t.deleteSelection()
			t.seeInsert()
			t.notifyYScrollbar()
			t.Display()
		}
	case platform.XK_v: // Ctrl+V: paste from clipboard
		if t.readOnly {
			return
		}
		t.App.Clipboard().Get(t.Win.PlatformID, ev.Time, func(text string) {
			if text == "" {
				return
			}
			t.undoStack.autoSeparator()
			t.deleteSelection()
			insertAt := t.doc.Marks["insert"].Pos
			endIdx := t.doc.Insert(insertAt, text)
			if t.undoEnabled {
				t.undoStack.RecordInsert(insertAt, endIdx, text)
			}
			t.doc.MarkSet("insert", endIdx)
			t.seeInsert()
			t.notifyYScrollbar()
			t.Display()
		})

	// --- Editing (blocked in read-only mode) ---
	case platform.XK_d: // Ctrl+D: delete char forward (Emacs)
		if t.readOnly {
			return
		}
		pos := t.doc.Marks["insert"].Pos
		if Compare(pos, t.doc.EndIndex()) < 0 {
			nextPos := Forward(pos, 1, t.doc)
			text := t.doc.Get(pos, nextPos)
			t.doc.Delete(pos, nextPos)
			if t.undoEnabled {
				t.undoStack.RecordDelete(pos, nextPos, text)
			}
			t.notifyYScrollbar()
			t.Display()
		}
	case platform.XK_k: // Ctrl+K: kill to end of line (Emacs)
		if t.readOnly {
			return
		}
		pos := t.doc.Marks["insert"].Pos
		lineEnd := LineEnd(pos.Line, t.doc)
		if Compare(pos, lineEnd) == 0 {
			// At end of line: delete the newline joining with next line.
			if pos.Line < t.doc.LineCount() {
				nextPos := Index{Line: pos.Line + 1, Char: 0}
				text := t.doc.Get(pos, nextPos)
				t.doc.Delete(pos, nextPos)
				if t.undoEnabled {
					t.undoStack.RecordDelete(pos, nextPos, text)
				}
			}
		} else {
			text := t.doc.Get(pos, lineEnd)
			t.doc.Delete(pos, lineEnd)
			if t.undoEnabled {
				t.undoStack.RecordDelete(pos, lineEnd, text)
			}
		}
		t.notifyYScrollbar()
		t.Display()
	case platform.XK_w: // Ctrl+W: cut selection (Emacs kill-region)
		if t.readOnly {
			return
		}
		if sel := t.SelectedText(); sel != "" {
			t.App.Clipboard().Set(t.Win.PlatformID, sel, ev.Time)
			t.deleteSelection()
			t.seeInsert()
			t.notifyYScrollbar()
			t.Display()
		}
	case platform.XK_z: // Ctrl+Z: undo
		t.Edit("undo")
	case platform.XK_y: // Ctrl+Y: redo
		t.Edit("redo")
	}
}

// clickCounter counts repeated presses of one button nearby, as the
// binding engine's updateClickState does (tkBind.c's MatchEventNearby).
type clickCounter struct {
	time         platform.Timestamp
	btn          uint
	rootX, rootY int
	n            int
}

// count records a press and returns how many presses it makes in a row.
func (c *clickCounter) count(ev *event.Event) int {
	const doubleClickMs, nearbyPixels = 500, 5
	near := func(a, b int) bool { return a-b <= nearbyPixels && b-a <= nearbyPixels }
	if c.n > 0 && c.btn == ev.Button && uint64(ev.Time)-uint64(c.time) <= doubleClickMs &&
		near(ev.RootX, c.rootX) && near(ev.RootY, c.rootY) {
		c.n++
	} else {
		c.n = 1
	}
	c.time, c.btn, c.rootX, c.rootY = ev.Time, ev.Button, ev.RootX, ev.RootY
	return c.n
}

// pointedIndex returns the character or image that covers a point, whose tags
// the pointer is on, where indexFromPixel returns the closest gap.
func (t *TextWidget) pointedIndex(x, y int) Index {
	dlines := t.computeVisibleLines()
	if t.layout.key.floats {
		for _, f := range t.floatsVisible(dlines) {
			fx := t.insetX - t.xOffset + f.x
			if f.ei.float == FloatRight {
				fx += f.ei.padX
			}
			if x < fx || x >= fx+f.ei.img.Width() || y < f.y || y >= f.y+f.ei.img.Height() {
				continue
			}
			at := Index{}
			t.doc.eachImage(func(pos Index, ei *embImage) {
				if ei == f.ei {
					at = pos
				}
			})
			if at.Line > 0 {
				return at
			}
		}
	}
	idx := t.indexFromPixel(x, y)
	if idx.Char > 0 {
		before := Index{Line: idx.Line, Char: idx.Char - 1}
		if ei := t.doc.imageAt(before); ei != nil && ei.float != FloatNone {
			return idx // it has no place in the line
		}
		if bx, _, w, _, ok := t.BBox(before); ok && x >= bx && x < bx+w {
			if dl, found := t.visibleDLine(before); found && y >= t.insetY+dl.y && y < t.insetY+dl.y+dl.height {
				return before
			}
		}
	}
	return idx
}
