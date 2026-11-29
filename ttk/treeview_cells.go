// Treeview cell selection: tk/generic/ttk/ttkTreeview.c (GetCellFromObj,
// CellSelectionRange, TreeviewCellSelectionCommand).
package ttk

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// TreeSelectType is -selecttype: what a click or a key selects.
type TreeSelectType int

const (
	TreeSelectItem TreeSelectType = iota // whole items (Selection)
	TreeSelectCell                       // single cells (CellSelection)
)

// TreeviewSelectType sets -selecttype.
func TreeviewSelectType(t TreeSelectType) TreeviewOption {
	return func(tv *Treeview) { tv.selectType = t }
}

// ErrCellNotShown is returned by the cell selection ranges for a cell
// whose column is not shown ("Cell id must be in a visible column").
var ErrCellNotShown = errors.New("ttk: treeview cell is not in a shown column")

// Cell names a treeview cell: an item ID and a column, which is a column
// ID, "#n" for display column n (#0 is the tree column) or an index in
// -columns, as for ColumnConfigure.
type Cell struct {
	Item, Column string
}

// cellRef is a TreeCell: a resolved Cell.
type cellRef struct {
	item *TreeItem
	col  *TreeColumn
}

// findCell is GetCellFromObj without displayColumnOnly.
func (tv *Treeview) findCell(c Cell) (cellRef, error) {
	item, err := tv.findItem(c.Item)
	if err != nil {
		return cellRef{}, err
	}
	col, err := tv.findColumn(c.Column)
	if err != nil {
		return cellRef{}, err
	}
	return cellRef{item, col}, nil
}

// The cell selection lives on the items as the columns selected in each,
// in the order they were selected (item->selObj). Unlike Tk, which keeps
// the column as it was named, a column is kept as itself: "#n" names stay
// with the column they named when -displaycolumns changes.

// CellSelection returns the selected cells in tree order, each item's in
// the order they were selected, with the column as its ID ("#0" for the
// tree column).
func (tv *Treeview) CellSelection() []Cell {
	var cells []Cell
	tv.preorder(func(item *TreeItem) {
		for _, col := range tv.cellSel[item.ID] {
			cells = append(cells, Cell{item.ID, col.ID})
		}
	})
	return cells
}

// CellSelected reports whether a cell is selected.
func (tv *Treeview) CellSelected(c Cell) bool {
	ref, err := tv.findCell(c)
	return err == nil && slices.Contains(tv.cellSel[ref.item.ID], ref.col)
}

type cellOp int

const (
	cellSet cellOp = iota
	cellAdd
	cellRemove
	cellToggle
)

// The cell selection calls are TreeviewCellSelectionCommand's set, add,
// remove and toggle: an unknown item (ErrNoItem) or column (ErrNoColumn)
// is an error and leaves the selection as it was. A change sends
// <<TreeviewSelect>> and calls OnSelect.

// CellSelectionSet sets the cell selection to the given cells.
func (tv *Treeview) CellSelectionSet(cells ...Cell) error { return tv.cellSelect(cellSet, cells) }

// CellSelectionAdd adds cells to the cell selection.
func (tv *Treeview) CellSelectionAdd(cells ...Cell) error { return tv.cellSelect(cellAdd, cells) }

// CellSelectionRemove removes cells from the cell selection.
func (tv *Treeview) CellSelectionRemove(cells ...Cell) error {
	return tv.cellSelect(cellRemove, cells)
}

// CellSelectionToggle toggles the selection state of each cell.
func (tv *Treeview) CellSelectionToggle(cells ...Cell) error {
	return tv.cellSelect(cellToggle, cells)
}

func (tv *Treeview) cellSelect(op cellOp, cells []Cell) error {
	refs := make([]cellRef, len(cells))
	for i, c := range cells {
		ref, err := tv.findCell(c)
		if err != nil {
			return err
		}
		refs[i] = ref
	}
	changed := false
	if op == cellSet {
		changed = tv.clearCellSelection()
		op = cellAdd
	}
	for _, ref := range refs {
		changed = tv.changeCell(ref.item, ref.col, op) || changed
	}
	tv.cellSelectionDone(changed)
	return nil
}

// The range calls are "cellselection set|add|remove|toggle from to": they
// work on the rectangle from one cell to the other, the shown columns
// between them by the items between them in tree order (descendants of
// closed items included). Both cells must be in shown columns
// (ErrCellNotShown); only set changes cells outside the rectangle.

// CellSelectionSetRange sets the cell selection to the rectangle.
func (tv *Treeview) CellSelectionSetRange(from, to Cell) error {
	return tv.cellSelectRange(cellSet, from, to)
}

// CellSelectionAddRange adds the rectangle to the cell selection.
func (tv *Treeview) CellSelectionAddRange(from, to Cell) error {
	return tv.cellSelectRange(cellAdd, from, to)
}

// CellSelectionRemoveRange removes the rectangle from the cell selection.
func (tv *Treeview) CellSelectionRemoveRange(from, to Cell) error {
	return tv.cellSelectRange(cellRemove, from, to)
}

// CellSelectionToggleRange toggles each cell in the rectangle.
func (tv *Treeview) CellSelectionToggleRange(from, to Cell) error {
	return tv.cellSelectRange(cellToggle, from, to)
}

// cellSelectRange is CellSelectionRange.
func (tv *Treeview) cellSelectRange(op cellOp, from, to Cell) error {
	shown := tv.shownColumns()
	resolve := func(c Cell) (cellRef, int, error) {
		ref, err := tv.findCell(c)
		if err != nil {
			return ref, 0, err
		}
		n := slices.Index(shown, ref.col)
		if n < 0 {
			return ref, 0, fmt.Errorf("%w: %q", ErrCellNotShown, c.Column)
		}
		return ref, n, nil
	}
	a, an, err := resolve(from)
	if err != nil {
		return err
	}
	b, bn, err := resolve(to)
	if err != nil {
		return err
	}
	cols := shown[min(an, bn) : max(an, bn)+1]

	// Order the rows by tree position; Tk walks NextPreorder from the
	// first to the second, which also covers a detached end on its own.
	pos := map[*TreeItem]int{}
	n := 0
	tv.preorder(func(item *TreeItem) { pos[item] = n; n++ })
	first, last := a.item, b.item
	if pa, ok := pos[first]; ok {
		if pb, ok := pos[last]; ok && pa > pb {
			first, last = last, first
		}
	}

	changed := false
	if op == cellSet {
		changed = tv.clearCellSelection()
		op = cellAdd
	}
	for item := first; item != nil; item = tv.nextPreorder(item) {
		for _, col := range cols {
			changed = tv.changeCell(item, col, op) || changed
		}
		if item == last {
			break
		}
	}
	tv.cellSelectionDone(changed)
	return nil
}

// nextPreorder is NextPreorder: the next item in tree order over all
// descendants, or nil after the last.
func (tv *Treeview) nextPreorder(item *TreeItem) *TreeItem {
	if len(item.Children) > 0 {
		return item.Children[0]
	}
	for ; item != nil && item != tv.root; item = item.Parent {
		if p := item.Parent; p != nil {
			if i := slices.Index(p.Children, item); i+1 < len(p.Children) {
				return p.Children[i+1]
			}
		}
	}
	return nil
}

// changeCell is SelObjChangeElement for cellAdd, cellRemove and
// cellToggle; it reports whether the selection changed.
func (tv *Treeview) changeCell(item *TreeItem, col *TreeColumn, op cellOp) bool {
	sel := tv.cellSel[item.ID]
	i := slices.Index(sel, col)
	switch {
	case i >= 0 && op == cellAdd, i < 0 && op == cellRemove:
		return false
	case i >= 0:
		sel = slices.Delete(sel, i, i+1)
	default:
		sel = append(sel, col)
	}
	if len(sel) == 0 {
		delete(tv.cellSel, item.ID)
	} else {
		if tv.cellSel == nil {
			tv.cellSel = make(map[string][]*TreeColumn)
		}
		tv.cellSel[item.ID] = sel
	}
	return true
}

// clearCellSelection is CellSelectionClear.
func (tv *Treeview) clearCellSelection() bool {
	changed := len(tv.cellSel) > 0
	tv.cellSel = nil
	return changed
}

func (tv *Treeview) cellSelectionDone(changed bool) {
	if changed {
		tv.selectionChanged()
	}
	tv.scheduleRedisplay()
}

// IdentifyCell returns the cell at x, y with its column as "#n" ("identify
// cell"); ok is false when there is no item or column there.
func (tv *Treeview) IdentifyCell(x, y int) (c Cell, ok bool) {
	id := tv.IdentifyItem(y)
	col, _ := tv.columnAt(x)
	if id == "" || col == nil {
		return Cell{}, false
	}
	return Cell{id, "#" + strconv.Itoa(tv.displayNumber(col))}, true
}
