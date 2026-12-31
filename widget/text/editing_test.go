package text

import (
	"strings"
	"testing"

	"github.com/takigo/takigo/event"
	"github.com/takigo/takigo/platform"
)

func editWidget(t *testing.T, wrap WrapMode, text string) *TextWidget {
	t.Helper()
	w, _ := newTestPeer(NewDocument(), 107, 100)
	w.wrapMode, w.insertWidth = wrap, 2
	w.doc.Insert(Index{1, 0}, text)
	w.doc.MarkSet("insert", Index{1, 0})
	return w
}

func selection(w *TextWidget) string { return w.SelectedText() }

func TestInsertAboveViewKeepsText(t *testing.T) {
	w := scrolledWidget(t, NewDocument(), 300)
	top := w.topLine
	w.Insert("1.0", "a\nb\nc\n")
	if w.topLine != top+3 {
		t.Errorf("topLine = %d, want %d", w.topLine, top+3)
	}
	w.Insert(Index{Line: w.topLine}, "new\n")
	if w.topLine != top+3 {
		t.Errorf("an insert at the top line moved it to %d", w.topLine)
	}
}

func TestSeeScrollsSideways(t *testing.T) {
	w := editWidget(t, WrapNone, strings.Repeat("x", 100))
	w.See("1.100")
	if want := 700 + 2 - 107; w.xOffset != want {
		t.Errorf("at the end xOffset = %d, want %d", w.xOffset, want)
	}
	w.See("1.80")
	if want := 560; w.xOffset != want {
		t.Errorf("a little to the left xOffset = %d, want %d", w.xOffset, want)
	}
	w.See("1.0")
	if w.xOffset != 0 {
		t.Errorf("at the start xOffset = %d", w.xOffset)
	}
	w.XView(100000)
	if want := 700 + 2 - 107; w.xOffset != want {
		t.Errorf("past the end xOffset = %d, want %d", w.xOffset, want)
	}
	w = editWidget(t, WrapWord, strings.Repeat("word ", 40))
	w.See("1.199")
	if w.xOffset != 0 || w.estimateMaxLineWidth() > 107 {
		t.Errorf("wrapped text: xOffset %d, width %d", w.xOffset, w.estimateMaxLineWidth())
	}
}

func TestUndoMovesInsert(t *testing.T) {
	w := editWidget(t, WrapNone, "one\ntwo\n")
	w.Insert("2.3", "!!")
	w.SetInsertPos("1.0")
	w.Edit("undo")
	if got := w.doc.Marks["insert"].Pos; got != (Index{2, 3}) {
		t.Errorf("after undo insert is at %v", got)
	}
	w.SetInsertPos("1.0")
	w.Edit("redo")
	if got := w.doc.Marks["insert"].Pos; got != (Index{2, 5}) {
		t.Errorf("after redo insert is at %v", got)
	}
}

func TestAutoSeparatorsOff(t *testing.T) {
	w := editWidget(t, WrapNone, "abc")
	u := w.doc.UndoStack()
	if u.CanUndo() || u.CanRedo() {
		t.Error("a new history can undo or redo")
	}
	AutoSeparators(false)(w)
	w.Delete("1.0", "1.1")
	w.Insert("1.0", "X")
	w.Delete("1.2", "1.3")
	w.Edit("separator")
	AutoSeparators(true)(w)
	if !u.CanUndo() {
		t.Fatal("nothing to undo")
	}
	w.Edit("undo")
	if got := w.Get("1.0", "end"); got != "abc" {
		t.Errorf("one undo gives %q", got)
	}
	w.Edit("redo")
	if got := w.Get("1.0", "end"); got != "Xb" || u.CanRedo() {
		t.Errorf("one redo gives %q", got)
	}
}

func TestClicksSelect(t *testing.T) {
	w := editWidget(t, WrapNone, "one two\nthree four")
	drag := func(mode selectMode, from, to Index) {
		w.selMode, w.selAnchor = mode, from
		w.selectTo(to)
	}
	drag(selectWord, Index{1, 5}, Index{1, 5})
	if got := selection(w); got != "two" {
		t.Errorf("a word: %q", got)
	}
	drag(selectWord, Index{1, 5}, Index{2, 2})
	if got := selection(w); got != "two\nthree" {
		t.Errorf("words: %q", got)
	}
	drag(selectWord, Index{2, 7}, Index{1, 1})
	if got := selection(w); got != "one two\nthree four" {
		t.Errorf("words upwards: %q", got)
	}
	drag(selectLine, Index{1, 5}, Index{1, 5})
	if got := selection(w); got != "one two\n" {
		t.Errorf("a line: %q", got)
	}
	drag(selectLine, Index{2, 1}, Index{2, 1})
	if got := selection(w); got != "three four" {
		t.Errorf("the last line: %q", got)
	}
	drag(selectChar, Index{1, 2}, Index{1, 4})
	w.resetAnchor(Index{1, 6})
	w.selectTo(Index{1, 6})
	if got := selection(w); got != "e tw" {
		t.Errorf("extended: %q", got)
	}
	w.resetAnchor(Index{1, 0})
	w.selectTo(Index{1, 0})
	if got := selection(w); got != "one tw" {
		t.Errorf("extended to the left: %q", got)
	}
}

func TestUpDownKeepsColumn(t *testing.T) {
	w := editWidget(t, WrapWord, "aaaa bbbb cccc dddd\nx\n\nabcdefgh")
	w.doc.MarkSet("insert", Index{1, 3})
	key := func(k platform.KeySym) Index {
		w.handleKeyPress(&event.Event{Type: event.KeyPressType, KeySym: k})
		return w.doc.Marks["insert"].Pos
	}
	var got []Index
	for range 4 {
		got = append(got, key(platform.XK_Down))
	}
	want := []Index{{1, 18}, {2, 1}, {3, 0}, {4, 3}}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Down leads to %v, want %v", got, want)
		}
	}
	for range 4 {
		got[0] = key(platform.XK_Up)
	}
	if got[0] != (Index{1, 3}) {
		t.Errorf("Up leads back to %v", got[0])
	}
}

func TestElidedLinesAreSkipped(t *testing.T) {
	w := editWidget(t, WrapNone, "1\n2\n3\n4\n5")
	w.doc.tag("hide").Elide, w.doc.tag("hide").ElideSet = true, true
	w.TagAdd("hide", "2.0", "4.0")
	if got := w.totalDisplayLines(); got != 3 {
		t.Errorf("%d display lines", got)
	}
	w.handleKeyPress(&event.Event{Type: event.KeyPressType, KeySym: platform.XK_Down})
	if got := w.doc.Marks["insert"].Pos; got.Line != 4 {
		t.Errorf("Down leads to %v", got)
	}
	w.TagAdd("hide", "5.0", "end")
	var lines []int
	for _, l := range w.ScreenLines() {
		lines = append(lines, l.Start.Line)
	}
	if len(lines) != 2 || lines[0] != 1 || lines[1] != 4 {
		t.Errorf("lines %v are on the screen", lines)
	}
}

func TestColorTagKeepsLayout(t *testing.T) {
	w := editWidget(t, WrapNone, "a\nb")
	w.layout.ensureAll()
	w.doc.TagConfigure("fg", nil, nil, TagUnderline(true))
	w.layout.check()
	if !w.layout.lines[0].valid {
		t.Error("a tag that styles text only invalidated the layout")
	}
	w.doc.TagConfigure("fg", nil, nil, TagElide(true))
	w.layout.check()
	if w.layout.lines[0].valid {
		t.Error("a tag that hides text kept the layout")
	}
}

func TestShiftExtendsGivenSelection(t *testing.T) {
	w := editWidget(t, WrapNone, "one two three")
	w.TagAdd("sel", "1.4", "1.7")
	w.SetInsertPos("1.7")
	w.handleKeyPress(&event.Event{Type: event.KeyPressType, KeySym: platform.XK_Right, State: platform.ShiftMask})
	if got := selection(w); got != "two " {
		t.Errorf("selected %q", got)
	}
	w.TagRemove("sel", "1.0", "end")
	w.TagAdd("sel", "1.4", "1.7")
	w.SetInsertPos("1.4")
	w.handleKeyPress(&event.Event{Type: event.KeyPressType, KeySym: platform.XK_Left, State: platform.ShiftMask})
	if got := selection(w); got != " two" {
		t.Errorf("selected %q", got)
	}
}

func TestGrowingWindowFillsItself(t *testing.T) {
	w := editWidget(t, WrapNone, strings.Repeat("x\n", 9)+"x")
	w.Win.Height = 1
	w.YView(5)
	w.Win.Height = 1000
	w.handleConfigure(&event.Event{Type: event.ConfigureType})
	if w.topLine != 1 {
		t.Errorf("topLine = %d with room for all lines", w.topLine)
	}
}
