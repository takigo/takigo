package ttk

import (
	"slices"
	"sort"

	"github.com/takigo/takigo/draw"
	"github.com/takigo/takigo/font"
	"github.com/takigo/takigo/option"
	"github.com/takigo/takigo/platform"
)

// Display renders the treeview to its window via double-buffered pixmap.
func (tv *Treeview) Display() {
	if tv.Destroyed() {
		return
	}
	win := tv.Win
	if win.PlatformID == 0 || !win.IsViewable() {
		return
	}

	d := win.Display.Server
	gc := win.GC
	// Content is drawn in the area inside the Treeview.field border.
	fb := treeviewFieldBorder
	width := win.Width - 2*fb
	height := win.Height - 2*fb

	if width <= 0 || height <= 0 {
		return
	}
	// TreeviewDoLayout: fit the columns to the tree area.
	tv.resizeColumns(width)
	tv.notifyXScrollbar()
	// Headings and cells scroll; row backgrounds span the unscrolled width.
	x0 := -tv.xFirst

	pixDrawable := tv.backBuffer(width, height)
	if pixDrawable == 0 {
		return
	}

	// Colors from style.
	bg := LookupColor(tv.Context.Style, "-background", tv.State, 0xd9d9d9)
	fg := LookupColor(tv.Context.Style, "-foreground", tv.State, 0x000000)
	fieldBg := LookupColor(tv.Context.Style, "-fieldbackground", tv.State, 0xffffff)
	selBg := LookupColor(tv.Context.Style, "-selectbackground", tv.State, 0x4a6984)
	selFg := LookupColor(tv.Context.Style, "-selectforeground", tv.State, 0xffffff)

	// Fill background.
	d.SetForeground(gc, bg)
	d.FillRectangle(pixDrawable, gc, 0, 0, uint(width), uint(height))

	// Field area (white background for items).
	itemAreaY := tv.headerOffset()
	itemAreaH := height - itemAreaY
	if itemAreaH > 0 {
		d.SetForeground(gc, fieldBg)
		d.FillRectangle(pixDrawable, gc, 0, itemAreaY, uint(width), uint(itemAreaH))
	}

	_, isDF := tv.Font.(platform.DrawableFont)
	if !isDF {
		d.CopyArea(pixDrawable, win.Drawable(), gc, 0, 0, uint(width), uint(height), fb, fb)
		d.Flush()
		return
	}

	m := tv.Font.Metrics()
	fgR, fgG, fgB := colorToRGB16(fg)
	selFgR, selFgG, selFgB := colorToRGB16(selFg)

	shown := tv.shownColumns()
	nTitle, titleW := tv.titleCount(), tv.titleWidth()

	// --- Draw headings ---
	if tv.showHeadings {
		headBg := LookupColor(tv.Context.Style, "-background", tv.State, 0xd9d9d9)
		border := draw.NewBorderFromPixel(headBg)

		heading := func(col *TreeColumn, colX int) {
			draw.Fill3DRectangle(d, pixDrawable, gc, border,
				colX, 0, col.Width, tv.headingHeight, 1, option.ReliefRaised)
			sorted := tv.sortInd != nil && tv.sortInd.columnID == col.ID
			if col.HeadingText != "" {
				// Treeheading.border is 1px and the Heading style has no padding.
				textW := col.Width - 2
				if sorted {
					textW -= 12
				}
				if textW > 0 {
					tv.drawAlignedText(tv.headingFont(), pixDrawable, colX+1, 0, textW,
						tv.headingHeight, col.HeadingText, col.HeadingAnchor, fg, fgR, fgG, fgB)
				}
			}
			if sorted {
				tv.drawSortIndicator(d, pixDrawable, gc, colX+col.Width-14, tv.headingHeight/2, tv.sortInd.reverse, fg)
			}
		}

		// DrawHeadings: the scrolled headings, then the title ones over them.
		colX := x0 + titleW
		for _, col := range shown[nTitle:] {
			if colX+col.Width > titleW {
				heading(col, colX)
			}
			colX += col.Width
		}
		end := max(colX, titleW)
		colX = 0
		for _, col := range shown[:nTitle] {
			heading(col, colX)
			colX += col.Width
		}

		// Fill remainder of heading row.
		if end < width {
			draw.Fill3DRectangle(d, pixDrawable, gc, border,
				end, 0, width-end, tv.headingHeight, 1, option.ReliefRaised)
		}
	}

	// Stripe color: slightly darker than field background.
	stripeBg := darkenFieldColor(fieldBg, 13)

	// --- Draw items ---
	visRows := tv.visibleRows()
	for i := range visRows {
		idx := tv.rowOnScreen(i)
		if idx >= len(tv.displayList) {
			break
		}

		entry := tv.displayList[idx]
		item := entry.item
		depth := entry.depth
		rowY := itemAreaY + i*tv.rowHeight

		isSelected := tv.selection[item.ID]
		isFocused := tv.focus == item.ID
		striped := tv.Stripe && idx%2 == 1
		look := tv.itemLook(item, striped)

		// PrepareItem: the style's selected map beats the tags, the tags
		// beat the (striped) field background.
		rowBg := fieldBg
		switch {
		case isSelected:
			rowBg = selBg
		case look.background != nil:
			rowBg = *look.background
		case striped:
			rowBg = stripeBg
		}
		if rowBg != fieldBg {
			d.SetForeground(gc, rowBg)
			d.FillRectangle(pixDrawable, gc, 0, rowY, uint(width), uint(tv.rowHeight))
		}

		textPixel := fg
		textR, textG, textB := fgR, fgG, fgB
		switch {
		case isSelected:
			textPixel = selFg
			textR, textG, textB = selFgR, selFgG, selFgB
		case look.foreground != nil:
			textPixel = *look.foreground
			textR, textG, textB = colorToRGB16(textPixel)
		}
		itemFont, im := tv.Font, m
		if look.font != nil {
			if _, ok := look.font.(platform.DrawableFont); ok {
				itemFont, im = look.font, look.font.Metrics()
			}
		}

		// A selected cell redraws the row background over its column
		// with the selected look (DrawCells, DrawItem).
		cellSel := tv.cellSel[item.ID]
		cellLook := func(col *TreeColumn, x int) (bg, pixel uint64, r, g, b uint16) {
			if isSelected || !slices.Contains(cellSel, col) {
				return rowBg, textPixel, textR, textG, textB
			}
			d.SetForeground(gc, selBg)
			d.FillRectangle(pixDrawable, gc, x, rowY, uint(max(col.Width, 0)), uint(tv.rowHeight))
			return selBg, selFg, selFgR, selFgG, selFgB
		}

		// Tree column: the Item layout (ttkTreeview.c) in a parcel indented
		// by depth*indent: Treeitem.indicator (-indicatorsize 9p, odd, plus
		// -indicatormargins {1.5p 1.5p 3p 1.5p}) packed left even for leaves,
		// then Treeitem.image packed left (anchor w), then Treeitem.text.
		drawTree := func(colX int) {
			rowBg, textPixel, textR, textG, textB := cellLook(tv.column0, colX)
			parcelX := colX + depth*tv.indent
			indSize, ml, mt, mr, mb := indicatorMetrics()
			if len(item.Children) > 0 {
				// Unfilled node: its requested size, centred in the row.
				boxY := rowY + (tv.rowHeight-(indSize+mt+mb))/2
				tv.drawIndicator(d, pixDrawable, gc, Box{parcelX + ml, boxY + mt,
					indSize, indSize}, item.Open, textPixel)
			}
			textStartX := parcelX + indSize + ml + mr

			if img := tv.itemImage(item); img != nil {
				imgW := img.Width()
				imgH := img.Height()
				imgY := rowY + (tv.rowHeight-imgH)/2
				img.Draw(d, pixDrawable, gc, tv.Win.Depth,
					0, 0, imgW, imgH, textStartX, imgY, rowBg)
				textStartX += imgW
			}

			if item.Text != "" {
				textY := rowY + (tv.rowHeight-im.Linespace())/2 + im.Ascent
				maxW := tv.column0.Width - (textStartX - colX) - 4
				tv.drawClippedText(itemFont, pixDrawable, textStartX, textY, maxW,
					item.Text, textPixel, textR, textG, textB)
			}
		}
		drawColumn := func(col *TreeColumn, colX int) {
			if col == tv.column0 {
				drawTree(colX)
				return
			}
			val := ""
			if col.index < len(item.Values) {
				val = item.Values[col.index]
			}
			_, textPixel, textR, textG, textB := cellLook(col, colX)
			if val != "" {
				tv.drawAlignedText(itemFont, pixDrawable, colX+cellPadding, rowY, col.Width-2*cellPadding,
					tv.rowHeight, val, col.Anchor, textPixel, textR, textG, textB)
			}
		}

		// DrawItem: the scrolled columns, then the row background and the
		// title columns over them.
		colX := x0 + titleW
		for _, col := range shown[nTitle:] {
			if colX+col.Width >= titleW {
				drawColumn(col, colX)
			}
			colX += col.Width
		}
		if nTitle > 0 {
			d.SetForeground(gc, rowBg)
			d.FillRectangle(pixDrawable, gc, 0, rowY, uint(titleW), uint(tv.rowHeight))
			colX = 0
			for _, col := range shown[:nTitle] {
				drawColumn(col, colX)
				colX += col.Width
			}
		}

		// Focus dotted rectangle.
		if isFocused && tv.hasFocus {
			d.SetForeground(gc, fg)
			d.DrawRectangle(pixDrawable, gc, 0, rowY, uint(width-1), uint(tv.rowHeight-1))
		}
	}

	// Draw column separator lines in item area (only for columns with Separator set).
	if itemAreaH > 0 {
		sepColor := LookupColor(tv.Context.Style, "-bordercolor", tv.State, 0xa0a0a0)
		right := 0
		for i, col := range shown {
			right += col.Width
			x := right
			if i >= nTitle {
				if x -= tv.xFirst; x < titleW {
					continue
				}
			}
			if col.Separator {
				d.SetForeground(gc, sepColor)
				d.DrawLine(pixDrawable, gc, x-1, itemAreaY, x-1, height)
			}
		}
	}

	// Copy inside the field border, then draw the border around it.
	d.CopyArea(pixDrawable, win.Drawable(), gc, 0, 0, uint(width), uint(height), fb, fb)
	// Treeview.field: FieldElement's border is -fieldbackground's 3D border.
	border := draw.NewBorderFromPixel(fieldBg)
	draw.Draw3DRectangle(d, win.Drawable(), gc, border, 0, 0, win.Width, win.Height, fb, option.ReliefSunken)
	d.Flush()
}

func (tv *Treeview) drawAlignedText(f font.Font, drawable platform.DrawableID,
	x, y, maxW, h int, text string, anchor option.Anchor,
	pixel uint64, r, g, b uint16) {

	m := f.Metrics()
	textW := f.MeasureString(text)
	textY := y + (h-m.Linespace())/2 + m.Ascent

	textX := x
	switch anchor {
	case option.AnchorCenter, option.AnchorN, option.AnchorS:
		textX = x + (maxW-textW)/2
	case option.AnchorE, option.AnchorNE, option.AnchorSE:
		textX = x + maxW - textW
	default:
	}

	tv.drawClippedText(f, drawable, textX, textY, maxW, text, pixel, r, g, b)
}

func (tv *Treeview) drawClippedText(f font.Font, drawable platform.DrawableID,
	x, y, maxW int, text string, pixel uint64, r, g, b uint16) {

	df, ok := f.(platform.DrawableFont)
	if maxW <= 0 || !ok {
		return
	}
	textW := f.MeasureString(text)
	if textW <= maxW {
		df.DrawString(drawable, x, y, text, pixel, r, g, b)
		return
	}
	// Truncate with ellipsis.
	ellipsis := "..."
	ellW := f.MeasureString(ellipsis)
	avail := maxW - ellW
	if avail <= 0 {
		return
	}
	// Longest prefix, cut at a rune boundary, that fits: widths grow with
	// the prefix, so binary-search the rune starts.
	var cuts []int
	for i := range text {
		if i > 0 {
			cuts = append(cuts, i)
		}
	}
	n := sort.Search(len(cuts), func(k int) bool { return f.MeasureString(text[:cuts[k]]) > avail })
	if n > 0 {
		df.DrawString(drawable, x, y, text[:cuts[n-1]]+ellipsis, pixel, r, g, b)
	}
}

// drawIndicator ports TreeitemIndicatorDraw: an arrow outline sized by
// TtkArrowSize, centred in the (margin-padded) box b, drawn by TtkDrawArrow.
func (tv *Treeview) drawIndicator(d platform.DisplayServer, drawable platform.DrawableID, gc platform.GCID,
	b Box, open bool, pixel uint64) {
	var cx, cy int
	if open {
		h := b.Width / 2
		cx, cy = 2*h+1, h+1
		if (b.Height-cy)%2 == 1 {
			cy++
		}
	} else {
		h := b.Height / 2
		cx, cy = h+1, 2*h+1
		if (b.Width-cx)%2 == 1 {
			cx++
		}
	}
	b = StickBox(b, cx, cy, 0)
	var pts [4]draw.Point
	if open { // ArrowPoints, ARROW_DOWN
		h := (b.Width - 1) / 2
		x, y := b.X+h, b.Y+b.Height-1
		if b.Height <= h {
			h = b.Height - 1
		}
		pts = [4]draw.Point{{X: x, Y: y}, {X: x - h, Y: y - h}, {X: x + h, Y: y - h}, {X: x, Y: y}}
	} else { // ARROW_RIGHT
		h := (b.Height - 1) / 2
		x, y := b.X+b.Width-1, b.Y+h
		if b.Width <= h {
			h = b.Width - 1
		}
		pts = [4]draw.Point{{X: x, Y: y}, {X: x - h, Y: y - h}, {X: x - h, Y: y + h}, {X: x, Y: y}}
	}
	d.SetForeground(gc, pixel)
	for i := range 3 {
		d.DrawLine(drawable, gc, pts[i].X, pts[i].Y, pts[i+1].X, pts[i+1].Y)
	}
	d.DrawLine(drawable, gc, pts[2].X, pts[2].Y, pts[2].X, pts[2].Y)
}

func (tv *Treeview) drawSortIndicator(d platform.DisplayServer, drawable platform.DrawableID, gc platform.GCID,
	x, cy int, reverse bool, pixel uint64) {

	d.SetForeground(gc, pixel)

	if reverse {
		// Down arrow.
		points := []draw.Point{
			{X: x, Y: cy - 3},
			{X: x + 8, Y: cy - 3},
			{X: x + 4, Y: cy + 3},
		}
		draw.FillPolygon(d, drawable, gc, points)
	} else {
		// Up arrow.
		points := []draw.Point{
			{X: x + 4, Y: cy - 3},
			{X: x + 8, Y: cy + 3},
			{X: x, Y: cy + 3},
		}
		draw.FillPolygon(d, drawable, gc, points)
	}
}

// darkenFieldColor reduces each RGB channel of a pixel color by amount, clamping to 0.
func darkenFieldColor(pixel uint64, amount uint64) uint64 {
	r := (pixel >> 16) & 0xFF
	g := (pixel >> 8) & 0xFF
	b := pixel & 0xFF
	if r > amount {
		r -= amount
	} else {
		r = 0
	}
	if g > amount {
		g -= amount
	} else {
		g = 0
	}
	if b > amount {
		b -= amount
	} else {
		b = 0
	}
	return (r << 16) | (g << 8) | b
}

func colorToRGB16(pixel uint64) (uint16, uint16, uint16) {
	r := uint16((pixel>>16)&0xFF) * 257
	g := uint16((pixel>>8)&0xFF) * 257
	b := uint16((pixel)&0xFF) * 257
	return r, g, b
}
