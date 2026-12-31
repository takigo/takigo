package text

import (
	"github.com/takigo/takigo/cursor"
	"github.com/takigo/takigo/font"
	"github.com/takigo/takigo/screenunit"

	"github.com/takigo/takigo/color"
)

// WrapMode specifies how lines are wrapped at widget boundaries.
type WrapMode int

const (
	WrapNone WrapMode = iota // no wrapping, horizontal scrolling
	WrapChar                 // wrap at any character
	WrapWord                 // wrap at word boundaries
)

// TextOption configures a TextWidget.
type TextOption func(*TextWidget)

// Width sets the preferred width in characters.
func Width(w int) TextOption {
	return func(t *TextWidget) { t.prefWidth = w }
}

// Height sets the preferred height in lines.
func Height(h int) TextOption {
	return func(t *TextWidget) { t.prefHeight = h }
}

// WrapModeOpt sets the wrap mode.
func WrapModeOpt(mode WrapMode) TextOption {
	return func(t *TextWidget) { t.wrapMode = mode }
}

// Background sets the background color.
func Background[C color.Spec](name C) TextOption {
	return func(t *TextWidget) { t.SetBackgroundColor(name) }
}

// Foreground sets the text foreground color.
func Foreground[C color.Spec](name C) TextOption {
	return func(t *TextWidget) { t.SetForegroundColor(name) }
}

// FontOpt sets the font.
func FontOpt[F font.Spec](name F) TextOption {
	return func(t *TextWidget) { t.SetFont(name) }
}

// BorderWidthOpt sets the border width.
func BorderWidthOpt[L screenunit.Length](w L) TextOption {
	return func(t *TextWidget) { t.BorderWidth = screenunit.ToPixels(w) }
}

// HighlightThickness sets -highlightthickness.
func HighlightThickness[L screenunit.Length](n L) TextOption {
	return func(t *TextWidget) { t.HighlightWidth = screenunit.ToPixels(n) }
}

// TabWidth sets the tab width in characters.
func TabWidth(w int) TextOption {
	return func(t *TextWidget) { t.tabWidth = w }
}

// AutoSeparators turns off (or on again) the separators that the widget puts
// into the undo history by itself, when typing turns into deleting and the like
// (-autoseparators; on by default). Without them everything up to the next
// Edit("separator") is undone at once. As in Tk, peers share the setting.
func AutoSeparators(on bool) TextOption {
	return func(t *TextWidget) { t.undoStack.manual = !on }
}

// UndoOpt enables or disables undo/redo.
func UndoOpt(enabled bool) TextOption {
	return func(t *TextWidget) { t.undoEnabled = enabled }
}

// YScrollCommand sets the vertical scroll callback.
func YScrollCommand(fn func(first, last float64)) TextOption {
	return func(t *TextWidget) { t.YScrollCmd = fn }
}

// XScrollCommand sets the horizontal scroll callback.
func XScrollCommand(fn func(first, last float64)) TextOption {
	return func(t *TextWidget) { t.XScrollCmd = fn }
}

// InsertWidth sets the cursor width (Tk: -insertwidth).
func InsertWidth[L screenunit.Length](w L) TextOption {
	return func(t *TextWidget) { t.insertWidth = screenunit.ToPixels(w) }
}

// ReadOnly sets the text widget to read-only mode. Navigation and selection
// still work, but text insertion and deletion are blocked.
func ReadOnly(on bool) TextOption {
	return func(t *TextWidget) { t.readOnly = on }
}

// SetGridOpt enables or disables setgrid mode. When enabled, the nearest
// toplevel window's resize increments are set to the character cell size so
// that the window resizes in whole character increments (matching Tk's -setgrid).
func SetGridOpt(on bool) TextOption {
	return func(t *TextWidget) { t.setGrid = on }
}

// WheelStep sets how far one notch of the mouse wheel scrolls; 0 (the
// default) is Tk's 30 pixels at 96 DPI, scaled with the screen. Not in Tk.
func WheelStep[L screenunit.Length](step L) TextOption {
	return func(t *TextWidget) { t.wheelStep = max(screenunit.ToPixels(step), 0) }
}

// PadXOpt sets horizontal padding between the border and the text content.
func PadXOpt[L screenunit.Length](n L) TextOption {
	return func(t *TextWidget) { t.PadX = screenunit.ToPixels(n) }
}

// PadYOpt sets vertical padding between the border and the text content.
func PadYOpt[L screenunit.Length](n L) TextOption {
	return func(t *TextWidget) { t.PadY = screenunit.ToPixels(n) }
}

// Cursor sets the mouse cursor over the widget (-cursor; the I-beam by
// default). A tag's TagCursor overrides it over the tag's text.
func Cursor(shape cursor.Shape) TextOption {
	return func(t *TextWidget) {
		t.mouseCursor = shape
		if !t.tagCursorSet {
			t.Win.SetCursor(shape)
		}
	}
}
