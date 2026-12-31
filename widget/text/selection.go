package text

import (
	"time"
	"unicode"
)

// selectMode is the unit that a drag selects (Priv(selectMode)), numbered as
// the clicks that choose it.
type selectMode int

const (
	selectChar selectMode = iota + 1
	selectWord
	selectLine
)

// HasSelection returns true if there is an active selection.
func (t *TextWidget) HasSelection() bool {
	ranges := t.doc.TagRangesFor("sel")
	return len(ranges) > 0
}

// SelectedText returns the currently selected text, or "" if none.
func (t *TextWidget) SelectedText() string {
	ranges := t.doc.TagRangesFor("sel")
	if len(ranges) == 0 {
		return ""
	}
	return withoutPlaceholders(t.doc.Get(ranges[0].Start, ranges[0].End))
}

// SelectAll selects all text.
func (t *TextWidget) SelectAll() {
	t.clearSelection()
	start := Index{1, 0}
	end := t.doc.EndIndex()
	if Compare(start, end) < 0 {
		t.doc.TagAdd("sel", start, end)
		t.selAnchor = start
	}
}

// clearSelection removes the sel tag from the entire document.
func (t *TextWidget) clearSelection() {
	t.doc.TagRemove("sel", Index{1, 0}, t.doc.EndIndex())
}

// setSelection sets the selection between anchor and pos.
func (t *TextWidget) setSelection(anchor, pos Index) {
	lo, hi := anchor, pos
	if Compare(pos, anchor) < 0 {
		lo, hi = pos, anchor
	}
	if cur := t.doc.TagRangesFor("sel"); len(cur) == 1 && cur[0].Start == lo && cur[0].End == hi {
		return
	}
	t.clearSelection()
	if Compare(lo, hi) < 0 {
		t.doc.TagAdd("sel", lo, hi)
	}
}

// updateSelection extends or shrinks the selection from selAnchor to pos.
func (t *TextWidget) updateSelection(pos Index) {
	t.setSelection(t.selAnchor, pos)
}

// deleteSelection deletes the selected text and returns true,
// or returns false if no selection.
func (t *TextWidget) deleteSelection() bool {
	ranges := t.doc.TagRangesFor("sel")
	if len(ranges) == 0 {
		return false
	}
	sr := ranges[0]
	text := t.doc.Get(sr.Start, sr.End)
	t.clearSelection()
	t.doc.Delete(sr.Start, sr.End)
	if t.undoEnabled {
		t.undoStack.RecordDelete(sr.Start, sr.End, text)
	}
	t.doc.MarkSet("insert", sr.Start)
	return true
}

// resetAnchor ports tk::TextResetAnchor for a Shift click at idx: the end of
// the selection farther from idx stays, or the insert cursor without one.
func (t *TextWidget) resetAnchor(idx Index) {
	ranges := t.doc.TagRangesFor("sel")
	if len(ranges) == 0 {
		t.selAnchor = t.doc.Marks["insert"].Pos
		return
	}
	first, last := ranges[0].Start, ranges[len(ranges)-1].End
	dist := func(a, b Index) (int, int) {
		if a.Line != b.Line {
			return max(a.Line-b.Line, b.Line-a.Line), 0
		}
		return 0, max(a.Char-b.Char, b.Char-a.Char)
	}
	fl, fc := dist(idx, first)
	ll, lc := dist(idx, last)
	if Compare(idx, first) < 0 || Compare(idx, last) <= 0 && (fl < ll || fl == ll && fc < lc) {
		t.selAnchor = last
	} else {
		t.selAnchor = first
	}
}

// selectTo ports tk::TextSelectTo: it selects from the anchor to idx in whole
// characters, words or lines.
func (t *TextWidget) selectTo(idx Index) {
	first, last := t.selAnchor, idx
	if Compare(last, first) < 0 {
		first, last = last, first
	}
	switch t.selMode {
	case selectWord:
		first, _ = t.wordAround(first)
		_, last = t.wordAround(last)
	case selectLine:
		first, last = LineStart(first.Line), Clamp(Index{Line: last.Line + 1}, t.doc)
		if first.Line == t.doc.LineCount() || last.Line == first.Line {
			last = LineEnd(first.Line, t.doc)
		}
	default:
	}
	t.setSelection(first, last)
	t.doc.MarkSet("insert", idx)
	t.Display()
}

// wordAround returns the bounds of the word, of the white space or of the
// single other character at idx. The end of a line belongs to its last word.
func (t *TextWidget) wordAround(idx Index) (start, end Index) {
	line := t.doc.Lines[idx.Line-1].Text
	if len(line) == 0 {
		return idx, idx
	}
	at := min(idx.Char, len(line)-1)
	from, to := at, at+1
	for _, in := range []func(rune) bool{tkWordChar, unicode.IsSpace} {
		if !in(line[at]) {
			continue
		}
		for from > 0 && in(line[from-1]) {
			from--
		}
		for to < len(line) && in(line[to]) {
			to++
		}
	}
	return Index{Line: idx.Line, Char: from}, Index{Line: idx.Line, Char: to}
}

// autoScan ports tk::TextAutoScan: while a drag is outside the window the view
// scrolls and the selection follows.
func (t *TextWidget) autoScan(x, y int) {
	w, h := t.Win.Width, t.Win.Height
	if x >= 0 && x < w && y >= 0 && y < h {
		t.stopAutoScan()
		return
	}
	t.scanX, t.scanY = x, y
	if t.cancelScan == nil && t.App != nil {
		t.scanStep()
	}
}

func (t *TextWidget) scanStep() {
	t.cancelScan = nil
	if t.Destroyed() {
		return
	}
	w, h := t.Win.Width, t.Win.Height
	switch {
	case t.scanY >= h:
		t.YViewScrollPixels(1 + t.scanY - h)
	case t.scanY < 0:
		t.YViewScrollPixels(t.scanY - 1)
	case t.scanX >= w:
		t.XViewScroll(2, false)
	default:
		t.XViewScroll(-2, false)
	}
	idx := t.indexFromPixel(t.scanX, t.scanY)
	t.lastDragIdx = idx
	t.selectTo(idx)
	t.cancelScan = t.App.After(50*time.Millisecond, t.scanStep)
}

func (t *TextWidget) stopAutoScan() {
	if t.cancelScan != nil {
		t.cancelScan()
		t.cancelScan = nil
	}
}
