# Changelog

Versions follow [semantic versioning](https://semver.org); while the major
version is 0, a minor release may break the API and says so here.

## Unreleased

## v0.5.3 (2027-01-01)

- **canvas and SVG images: shapes are rasterized several times faster**, with
  the same pixels. A curve whose points are all in one place, such as the
  corner of a tiny rounded shape, was split up about 2000 times, and the edges
  of a shape were sorted slowly. A canvas with many texts or images between its
  shapes repaints with far fewer round trips to the display server.
- **ttk: a long text in a combobox or spinbox no longer covers the arrows**, but
  ends at them, as in Tk.
- **ttk: a `Toggleswitch` takes the keyboard focus** with Tab and is switched with
  the space key, as in Tk.
- **text: selecting and moving as in Tk.** A double click selects a word and a
  triple click a line, dragging on extends by words or lines, Shift-click
  extends the selection, and a drag outside the window scrolls. Shift and an
  arrow extend a selection that the program made from its other end. Up and Down go
  by display lines, keep their x position past short lines and skip elided
  lines.
- **text: the view follows the text.** Lines inserted above the view no longer
  move what it shows. `See` and typing scroll sideways too in text that does
  not wrap, `-xscrollcommand` is called when the text or the size changes, and
  the view does not go past the end of the widest line. A window that grows
  shows more above the end instead of space below it.
- **text: undo and redo put the insert mark where the text changed**, as in Tk.
  `AutoSeparators` is `-autoseparators`, and `UndoStack.CanUndo` and `CanRedo`
  are `edit canundo` and `edit canredo`.
- **text: an embedded window that asks for another size gets it** at once, as in
  Tk, and not only when the text changes or scrolls. The text now is the
  geometry manager of its windows, and forgets one that is destroyed or that
  another manager takes.
- **ttk: Left and Right move between the tabs of a notebook** that has the focus,
  as in Tk.
- **ttk: `Notebook.IndexAt` returns the tab at a place**, as `index @x,y` does,
  for the menu of a tab.
- **text: `ScreenLines` returns the display lines on the screen** with their
  positions, for line numbers and the like beside the text. Not in Tk.
- **text: eliding up to `end` hides the last line**, and a tag that does not
  change the layout, such as a colour, no longer lays all the text out again.
- **text: the bindings and the cursor of a tag work on all of an image**, not
  on its left half only, and on images that float.
- **A `<MouseWheel>` binding of a widget runs before its class scrolls** and can
  keep it from doing so, as in Tk and as for the other events.
- **menu: an arrow key in a menu without an enabled entry** no longer hangs the
  program.
- **SVG images: `viewBox` and `preserveAspectRatio`, as in Tk.** A document
  whose viewBox differs from its width and height was cropped instead of
  scaled, and one without width and height was refused.
- **ttk treeview: the style option `-rowheight`, as in Tk.** Without it rows
  are as high as the font, as before.
- **ttk notebook: tab changes, insertion and images.** `OnTabChanged` and
  `<<NotebookTabChanged>>` report a change of the selected tab, `Insert` adds
  or moves a tab, `Forget` removes one and `TabImage` shows an image beside
  the text. Themes set the colour of the tabs that are not selected with
  `-tabbackground` of `TNotebook.Tab`; the dark theme no longer draws them in
  light grey.

## v0.5.2 (2026-12-16)

- **Each app gets its own WM_CLASS class, so taskbars group its windows apart
  from other apps.** Every toplevel of an App now shares the application's
  name and class in WM_CLASS instead of the fixed class "Takigo", and an
  empty res_name on the main window is filled in. Desktop taskbars (KDE
  Plasma's, for one) group windows by this class and match an installed
  .desktop file by it. The default is the executable's base name, with the
  class in title case as in Tk; `takigo.AppName` and `takigo.ClassName` set
  them explicitly.

## v0.5.0 (2026-12-05)

- **ttk treeview: hidden items, as in Tk 9.** `ItemHidden(true)` on
  `Insert` and `SetItemHidden` port `item -hidden`: a hidden item and its
  descendants are left out of the view (rows, scrolling, stripes, `BBox`,
  `Identify*`) but stay in the tree; hiding the root `""` hides every
  item. As in Tk, Shift-click ranges and the arrow keys still pass
  through hidden items.
- **ttk treeview: frozen columns and rows, as in Tk 9.**
  `TreeviewTitleColumns(n)` (`-titlecolumns`) keeps the first n display
  columns from scrolling horizontally, and `TreeviewTitleItems(n)`
  (`-titleitems`) keeps the first n items from scrolling vertically.
  `YView` and `YVisibleRange` count the rows below the title items;
  `See`, `BBox`, the `Identify*` calls and column dragging account for
  both. A negative count is an option error.
- **ttk treeview: cell selection, as in Tk 9.** `TreeviewSelectType(TreeSelectCell)`
  makes clicks, Shift and Control clicks and the arrow keys select single
  cells. `CellSelection`, `CellSelectionSet/Add/Remove/Toggle` and their
  `…Range` forms port `cellselection`, and `IdentifyCell` ports `identify
  cell`. Selected cells are drawn with the selected colours, and a change
  sends `<<TreeviewSelect>>`. Unlike Tk's Keynav, Right reaches the last
  shown column.
- **ttk treeview: the item and column calls return errors, as Tk raises
  them (breaking).** `Insert` now returns `(string, error)`: change
  `id := tv.Insert(...)` to `id, err := tv.Insert(...)` (`id, _ :=` when
  the ID is generated and the parent exists, which cannot fail). An
  existing `ItemID` (`ErrItemExists`) or an unknown parent (`ErrNoItem`)
  no longer logs a warning and returns `""`, which callers could take for
  the root, or inserts under the root. `Delete`, `Detach`, `Move`,
  `SetItemText`, `SetItemValues`, `SetCellValue`, `SetItemOpen`,
  `SelectionSet/Add/Remove/Toggle`, `SetFocus`, `See`, `SortChildren`,
  `TagAdd`, `TagRemove`, `ColumnConfigure` and `HeadingConfigure` return
  an `error` wrapping `ErrNoItem`, `ErrNoColumn`, `ErrAncestry` (moving
  an item under itself) or `ErrRootItem` (deleting or detaching the root).
  Calls that list several items check all of them first, so a call that
  fails changes nothing. Before, unknown IDs were skipped and the rest
  applied. `Children` of an unknown item is nil, not the root's children.
  Existing statement calls still compile.

## v0.4.12 (2026-11-26)

- **spinbox, ttk spinbox: the arrow buttons show the normal pointer.** The
  text cursor (I-beam) now shows only over the text, as in Tk. The
  classic spinbox picks the cursor for each element as the pointer moves,
  as `EntryEventProc` does. The ttk spinbox shows the text cursor only
  over an editable textarea, as `ttk::spinbox::Motion` does.

## v0.4.11 (2026-11-26)

- **text: the mouse wheel scrolls by a steady distance, as in Tk 9.** The
  view keeps a pixel offset into its top display line (Tk's
  `topPixelOffset`), so a line can be partly above the view. A wheel
  notch scrolls 30 pixels at 96 DPI, scaled with the screen, as
  text.tcl's `MouseWheel` binding does, instead of 3 display lines; a
  page with a tall image or block no longer jumps a picture at a time.
  `WheelStep` (not in Tk) sets the distance. `YViewScrollPixels` is
  `yview scroll N pixels`, and `yview scroll N pages` now scrolls by
  pixels as Tk's does. `YViewMoveTo` shows exactly the pixel it is
  given. At the end of the text the last pixel sits at the bottom of the
  view rather than the top line starting whole. `See` puts a line below
  the view at its bottom, and scrolls when the line is only partly
  shown. `BBox` and `DLineInfo` port `bbox` and `dlineinfo`.

## v0.4.10 (2026-11-25)

- **text: `@x,y` above or below the text follows Tk.** A point above the
  first display line (as `@0,0` is, inside the padding) now means the
  start of that line instead of the last visible line, and one below the
  last line means the end of it. `YViewFractions` returns the view's
  first and last fractions (`yview` with no arguments).
- **richtext: a reflow keeps the view.** Rendering again after a width
  change scrolls back to the same fraction of the page instead of about
  a screen further down.

## v0.4.9 (2026-11-25)

- **text: `Dump`, per-tag selection colours, `-tabstyle`, double clicks.**
  `Dump` ports `dump` (text, marks, tag toggles, images and windows in
  order); `TagSelectBackground`/`TagSelectForeground` colour a tag's text
  while selected; `TabStyleOpt` and `TagTabStyle` choose tabular or
  word-processor tabs; `TagBind` takes `<Double-Button-N>` and
  `<Triple-Button-N>`, picked over `<Button-N>` as in Tk.
- **richtext: `colspan`, `rowspan` and images in table cells.** A
  rowspan cell's lines flow down the rows it spans.

- **richtext: table cells wrap.** Columns are sized as in CSS's automatic
  table layout (between their longest word and their unwrapped content,
  sharing the width available) and each cell is word-wrapped to its
  column; `<br>` and blocks inside a cell break its lines.
- **richtext: documents reflow.** A rendered document is rendered again
  when the widget's width changes, so tables and fitted images follow
  the window; `Reflow(false)` turns it off.
- **text: `Window().OnConfigure` callbacks run on resize.** The text
  widget never called its window's configure hooks.

- **text: floating images.** `ImageFloatOpt(FloatLeft|FloatRight)` takes
  an embedded image out of its line and puts it against a margin, with
  the lines beside it narrowed until its bottom, across logical lines;
  `TagClear` starts lines below the floats. richtext maps CSS `float` and
  `clear` to them.
- **text: nested block boxes are all drawn.** A line in several boxes
  drew only the innermost.

- **richtext: HTML in a text widget.** The new `widget/text/richtext`
  package renders a subset of HTML styled with a subset of CSS into a
  text widget: headings, paragraphs, inline styles, lists, quotations,
  code blocks, rules, links (with `#anchor` scrolling and `OnLink`),
  images (scaled to their CSS size and to the width available) and
  tables laid out on tab stops. `demos/richtext` shows it.
- **text: Tk's missing tag commands and options.** `TagDelete`,
  `TagRaise`, `TagLower`, `TagNames`, `TagNamesAt`, `TagRanges`,
  `TagNextRange` and `TagPrevRange`; tag options `TagElide`, `TagWrap`,
  `TagTabs`, `TagUnderlineFg`, `TagOverstrikeFg`, `TagLMarginColor` and
  `TagRMarginColor`; the widget's `Tabs` (with `ParseTabs` for Tk's
  `-tabs` strings, left, right, center and numeric stops) and `Cursor`.
  `TagBind` also fires `<Motion>`, `<Button-N>` and `<ButtonRelease-N>`
  for every button, with the `current` mark at the character under the
  pointer.
- **text: `Search` and `SearchAll`** port `search` (forwards and
  backwards, exact or regexp, `-nocase`, a stop index, wrapping).
- **text: `ImageCreate` takes options** (`ImageAlignOpt`, `ImagePadX`,
  `ImagePadY`, `ImageName`); `ImageConfigure`, `ImageAt` and
  `ImageNames` port `image configure` and `image names`. Images align
  top, center, bottom or on the baseline as in Tk.
- **text: block boxes, list markers, rules and tag cursors.** New tag
  options beyond Tk: `TagBlockBackground`, `TagBlockBorder`,
  `TagBlockPadding` and `TagBlockRadius` draw a box behind consecutive
  lines; `TagMarker` draws a bullet or number in the margin; `TagRule`
  draws a horizontal line; `TagCursor` sets the mouse cursor over a
  tag. A Classic App draws the box corners square.
- **text: lines with tag fonts wrap at the right place.** Wrapping
  measured every character in the widget's font, so text in a larger
  tag font ran past the right edge.
- **font: `Resolve(font.Attributes)` keeps pixel sizes and multi-word
  families.** It went through a descriptor string that turned a negative
  (pixel) size into 10 points and kept only the first word of a family
  such as "DejaVu Sans"; `Attributes.Descriptor` now writes those
  correctly too.

- **text: scrolls to the end of tall lines.** The highest a text can be
  scrolled is measured in pixels up from its end, as Tk's MeasureUp does,
  not in lines of the default font's height; a text whose last lines hold
  images, larger fonts or spacing showed less than its end.

## v0.4.8 (2026-11-24)

- **dialog: new SVG icon set.** The file dialog's folder, file, drive
  and new-folder icons and its back/forward/up/home toolbar glyphs are
  anti-aliased SVG drawings, scaled with the screen like Tk's own
  images. The glyphs use the ttk theme's foreground. The message box
  shows a drawn error, warning, information or question icon instead
  of a Unicode character; a Classic App shows Tk's `::tk::icons` images.
- **wm: `wm iconphoto -default`.** `WmInfo.SetIconPhotoDefault` sets the
  icon and gives it to every toplevel created afterwards.
- **wm: `iconbitmap`, `iconmask`, `iconposition`, `iconwindow`.** New
  `WmInfo` setters and getters write WM_HINTS (X11; Windows and macOS
  ignore these hints). WM_HINTS is now kept whole, so a state change no
  longer wipes the icon hints. An icon window reports the new `StateIcon`.
- **wm: `Iconify` and `Withdraw` before the first map work.** An App
  withdrawn before `MainLoop` stays hidden, and an iconified one starts
  minimized, as in Tk. `Toplevel.Show` respects the same states, and the
  new `WmInfo.Map` maps a toplevel in the state it was given.
- **wm: `State()` follows the window manager.** Minimizing or restoring a
  window from its title bar or the taskbar (X11 Map/Unmap, Windows
  `WM_SIZE`, macOS miniaturize) now changes the reported state.
- **macOS: `SetIconPhoto` sets the Dock icon**
  (`[NSApp setApplicationIconImage:]`), as Tk does.
- **Windows: window icons are freed with their window.** Before, each
  closed window that had an icon photo leaked two `HICON`s.
- **systray: the icon survives a tray restart.** On X11 the docked window
  sets `_XEMBED_INFO` (`XEMBED_MAPPED`). When the tray manager exits, the
  icon leaves the screen, and it docks again when a new manager sends
  `MANAGER`. On Windows the icon is added back when Explorer restarts
  (`TaskbarCreated`).
- **systray: `Configure(TrayImage(p))` with the same photo** shows its
  current pixels, and on X11 asks for the new size.
- **demos:** `windowicons` sets its icon through `SetIconPhoto`, so it
  also works on Windows and no longer darkens the globe's edges.
  `widget_demo` shows Tk's icon window on X11.
- **image: `NewPhotoFromSVG`** rasterizes SVG source at a scale, like
  `image create photo -format {svg -scale s} -data …`.
- **SVG: arcs and quadratic curves.** The built-in rasterizer now reads
  the `A`, `Q`, `T` and `S` path commands as Tk's nanosvg does. Before,
  it dropped them, so shapes such as Tk's question icon or
  `demos/images/Tcl.svg` came out distorted.

## v0.4.7 (2026-11-18)

- **menu: Tk's cascade arrow and check marks.** A cascade entry shows
  Tk's small raised 3D triangle instead of a font's ▶ glyph, and check
  and radio marks are drawn shapes that keep clear of the label.

## v0.4.6 (2026-11-13)

- **X11: an X protocol error no longer aborts the process.** The reader
  goroutine blocked in `XNextEvent` while the loop goroutine made round
  trips; an X error read during one made libX11 fail its
  `poll_for_event` assertion (SIGABRT). The loop goroutine now reads the
  events itself and the reader only waits for the connection to become
  readable (`event.EventWaiter`).
- **X11: no pixmap is requested at a size the protocol cannot carry.** A
  window wider or taller than 32767 pixels (a treeview column dragged to
  a huge width) made every redraw a BadValue and a run of BadDrawable
  errors; such a window is now drawn without a back buffer, or not at all.
- **ttk.Panedwindow: panes follow the panedwindow's map state.** Panes
  placed while the panedwindow was unmapped (in a toplevel shown later, or
  while pack-forgotten) were never mapped; they are now mapped and unmapped
  with it, like `ttkManager.c`'s MapNotify and UnmapNotify cases.
- **ttk.Treeview: `Insert` refuses an ID that exists.** It overwrote the
  item and left a row no call could delete; it now inserts nothing, logs
  "Item … already exists" and returns "". Generated IDs skip the IDs in
  use and are Tk's `I%03X`.
- **ttk.Treeview: mutators redraw at idle.** `SetItemText`,
  `SetItemValues`, `SetCellValue`, the selection, focus, tag, column,
  heading and view calls each drew the whole widget synchronously; a batch
  of them is now one redraw, as for `Insert` and `Delete`.
- **Listbox: `SelectionSet`, `SelectionClear` and `ItemConfigure` redraw**,
  and `SelectionClear` clamps its range to the items like Tk's
  `ListboxSelect` (`SelectionClear(0, math.MaxInt)` hung the event loop).
- **Menu: a click on an entry works without moving the pointer.** After a
  menu was posted under a stationary pointer every click was ignored until
  the mouse moved; a press on the menu now arms its release, as
  `tk::MenuButtonDown` does. The release of the posting press is still
  ignored.
- **Print dialog: the printer list's scrollbar thumb follows the view**
  (it was only set when the scrollbar appeared).
- **Release script: a failing `scripts/apidiff.sh` aborts the release**
  instead of reading as "no breaking API changes"; `apidiff.sh` exits
  non-zero when exporting or comparing fails.

## v0.4.5 (2026-11-10)

- **macOS: stippled fills.** `SetStipple` and `SetTSOrigin` were no-ops
  on Cocoa, so stippled canvas items, text tag stipples and disabled
  button images filled solid. Rectangles, polygons and arcs now draw
  FillStippled and FillOpaqueStippled through the stipple bitmap, tiled
  from the TS origin.
- **ttk.Panedwindow is Tk's ttk::panedwindow (breaking).** It was the
  classic panedwindow with a flat sash; it is now a themed widget ported
  from `ttkPanedwindow.c`: `PanedwindowOrient` (Tk's default is vertical),
  `PanedwindowWidth`/`Height`/`Style`, `Add(child, ttk.PaneWeight(n))`,
  `Insert`, `Forget`, `Pane`, `Panes`, `SashPos`, `SetSashPos` and
  `Identify`. Sashes come from the theme (clam's are 4.5p). The classic
  `panedwindow.PanedWindow` lost the ttk-only `FlatSash`, `Weighted`,
  `GripSize` and `SetWeight`.
- **Printing: `dialog.Print` is Tk's `tk print`.** It shows Tk's print
  dialog for a canvas or text widget (printer list from `lpstat` and
  `lpoptions`, copies, paper, scale, orientation and colour for a canvas,
  pages per sheet, text scale and pretty print for text) and sends the
  canvas's PostScript or the wrapped text to CUPS with `lpr`, like
  `print.tcl` on X11. Windows and macOS printing is not ported yet
  (`ErrPrintUnsupported`). The print demo's buttons now print.
  `canvas.Canvas.GetScrollRegion` was added.
- **systray: Tk's tray icon on X11 and Windows.** `TrayImage` sets the
  icon's image (X11 drew a placeholder circle), `Configure` changes
  image, tooltip and handlers, and `Exists` and `TrayIcon.Notify` were
  added. On X11 the icon takes the tray's background and shows its
  tooltip in a balloon like `systray.tcl`; on Windows the icon is a
  `Shell_NotifyIconW` icon and `Notify` shows a balloon on it, as Tk does
  (`ErrNoTray` before an icon exists). The systray demo now builds
  everywhere and matches Tk's. `platform.DisplayServer` gained
  `TrayManager`.
- **Disabled buttons and labels look like Tk's.** A disabled label,
  button, checkbutton or radiobutton stipples its image with gray50 in its
  background colour, and stipples the whole widget when it has no
  `-disabledforeground` (`TkpDisplayButton`). `button.State`,
  `radiobutton.State` and `label.State` set `-state`, which only the
  checkbutton had.
- **ttk.Treeview: the rest of Tk's treeview.** Tags (`TagConfigure` with
  `TagForeground`, `TagBackground`, `TagStripedBackground`, `TagFont`,
  `TagImage`; `TagAdd`, `TagRemove`, `TagHas`, `TagNames`, `TagDelete`,
  `TagBind`), `IdentifyRegion`/`Item`/`Column`/`Element`, `BBox`, `Next`,
  `Prev`, `Index`, `Detach`/`Detached`/`IsDetached`, `CellValue`,
  `SetCellValue`, `CellValues`, `SelectionToggle`, `DragColumn`/`Drop`,
  `Column`, `Columns` and `TreeviewDisplayColumns`. The treeview sends
  `<<TreeviewSelect>>`, `<<TreeviewOpen>>` and `<<TreeviewClose>>`. Its
  bindings now follow `treeview.tcl`: Right opens the focus item (it no
  longer jumps to the first child), Shift-click selects from the focus
  item over the whole tree, a heading's command runs on release, the
  indicator is hit where it is drawn and the column edge within Tk's
  4-pixel halo. `Selection` lists items under closed parents too, and
  `See` opens the item's ancestors.
- **ttk.Treeview scrolls horizontally.** `XView`, `XViewScroll`,
  `XViewMoveTo` and `XVisibleRange` port Tk's `xview` (pixel units), so
  `widget.ScrollX(tv)` drives a horizontal scrollbar; `XScrollCmd` is now
  called when the view changes, and Shift+wheel scrolls sideways. Headings
  and cells move with the view, clicks follow it, and a view left past the
  end by a resize slides back. The `tree` demo's horizontal scrollbar
  works.
- **More agent guides, skills and examples.** New area guides for the
  canvas, the text widget, bindings, the geometry managers and the
  dialogs (`canvas/AGENTS.md`, `widget/text/AGENTS.md`, `bind/AGENTS.md`,
  `geometry/AGENTS.md`, `dialog/AGENTS.md`); skills for porting a Tk
  option, cutting a release and checking the Windows backend under wine;
  an `llms.txt` index for models writing code with takigo; godoc examples
  for the packages that had none. `scripts/check_docs.sh` now also fails
  when the repository layout in `AGENTS.md` misses a directory.
  `widget/AGENTS.md` no longer claims that layout runs synchronously.
- **Windows: windows no longer open at the minimum size.** Resizing a
  toplevel below the system's minimum tracking size made Windows report a
  larger client area than requested, which was taken for a user resize and
  pinned the window small (the menu demo opened as a bare menubar). The
  backend now reports the requested size, as X does.
- **Windows: menus open.** Mapping a popup activated it, and the
  toplevel's resulting focus loss unposted the menu at once; popups now map
  without activation. Menus were also posted at the wrong place because
  coordinates translated to the root window were not screen coordinates.
  A menu opened by a click no longer closes when the release arrives:
  Windows reports a motion at the unchanged position when the popup takes
  the pointer, which counted as the pointer having moved.

## v0.4.4 (2026-11-02)

- **macOS: Option works as Alt again.** Option+letter reached widgets
  as the composed character ("ƒ" for Option+F) with Option removed, so
  `<Alt-…>` bindings and menu mnemonics never matched: Option+F did not
  open the widget demo's File menu. The key now arrives as the base keysym
  with Mod1 and the composed character as its string, so entries and text
  widgets still type "ƒ" (and the mnemonic then stays quiet). Bindings
  also accept Tk's `Command`, `Option` and `M1` modifier names.

## v0.4.3 (2026-10-30)

- **text: deleting text no longer panics a scrolled widget.** The view now follows the text when lines above it are removed and falls back inside the document when its line is gone (Delete, key bindings, undo, and edits made through a peer).

## v0.4.2 (2026-10-25)

- **X11: menu text is sharp under a compositor.** A posted menu no longer
  has a 1-pixel X window border, which Tk menus never had: KWin resampled
  the bordered override-redirect window and blurred its text. The raised
  3D border is still drawn, so the menu is 2 pixels smaller, as in Tk.

## v0.4.1 (2026-10-24)

- **ttk menubutton: clicking it opens its menu.** The menu was posted from
  the ButtonPress handler without skipping that press, so the same click
  closed it again (the ttkmenu demo's "Select a theme" did nothing).

- **macOS: a menu stays open after a single click.** Menus and combobox
  popdowns no longer take the key window from the main window, so the
  focus change that unposted the menu right after it opened is gone.

## v0.4.0 (2026-10-22)

- **The classic widgets follow Tk more closely.** The insert cursor of the
  entry, spinbox and text widget blinks (600 ms on, 300 ms off). A held
  scrollbar arrow or spinbox button repeats (`-repeatdelay`,
  `-repeatinterval`), and a spinbox drag out of the window scrolls and
  extends the selection. The listbox repaints after `See` and fires its
  selection callback for keyboard selections, a menu letter activates only
  an underlined entry, and the entry and spinbox gained `-insertwidth`,
  `-selectbackground`, `-selectforeground`, `-insertbackground`, `-anchor`,
  `-justify` and the `-state`/`-readonly` states.
- **The save dialog takes its extension from the file type.** Without
  `FileDefaultExtension`, a name typed without an extension gets the first
  `*.ext` pattern of the selected type (`*.tar.gz` counts), as in Tk.
  Choosing another type swaps the typed name's extension when that
  extension belongs to the old type (`report.png` → `report.jpg`); Classic
  mode keeps Tk's behaviour and leaves the name alone. The new
  `FileTypeVariable` (Tk's `-typevariable`) picks the initial type and
  returns the chosen one.
- **Text peers** repaint on each other's edits, share one undo history, let
  go of the document when destroyed and paint through the base's pixmap.
- **Themed styles work like Tk's.** A user `-style` survives theme changes;
  widget option beats style map beats style default; a child theme's style
  falls back to the parent's, also for derived names such as `My.TButton`
  and for styles registered later. Layouts fill one axis at a time.
- **Bindings and layout follow Tk.** `<Key-A>` is "A", multi-event bindings
  survive pointer visits elsewhere, and the later of two equally specific
  bindings wins. Pack no longer starves the other axis, grid shrinks an
  oversized child to its cell, and `rowconfigure`/`columnconfigure` merge
  options.
- **Windows and the App.** A toplevel without a `WM_DELETE_WINDOW` handler
  is destroyed on close; a grab is released when its window is destroyed;
  a focused window gets `FocusOut` on destroy; a user resize of one
  dimension is recorded. Window hooks live on the display and can be
  unregistered, and window warnings go to the App's logger.
- **`App.Appearance()`** reports the App's own mode without a D-Bus round
  trip (the desktop is asked at most every 30 s). The drag-and-drop manager
  is made with the App; `OnDrop` and `StartDrag` are loop-only.
- **The clipboard no longer loses a paste.** Each request has its own
  property (reused once answered), late answers are not handed to newer
  requests, and a refusal fails only its own window's requests.
- **macOS:** AppKit calls from other goroutines run on the main thread
  instead of waiting forever; calls from other threads are refused.
  **X11:** images no longer leak and show on 16-bit displays. **Windows:**
  1-bit bitmaps and stipples draw right, the GC is locked while drawn with,
  and a window destroyed from another thread is really destroyed.
- **`platform.Point` holds `int32` coordinates** instead of `int16`, so
  far-away shapes no longer wrap. This breaks its API for the 0.x releases.
- Smaller fixes: rectangle, oval and arc coordinates are copies; the
  anti-aliased canvas keeps its layer between repaints; a malformed SVG is
  an error; the file dialog's name list escapes quotes and backslashes (a
  typed `"C:\dir\"` closes the quotes); message-box text is anchored north
  west; the colour chooser's hex field moves the sliders. The option
  reference covers the dialogs and the App, and the tutorial fragments are
  compiled.

## v0.3.4 (2026-10-14)

- **The file dialogs have Alt mnemonics and back/forward history.** As in
  Tk's `tkfbox.tcl`, the captions and buttons underline a letter:
  Alt+N (file name), Alt+T (file type), Alt+H (hidden files), Alt+O/S
  (Open/Save, following the button's current text), Alt+C (Cancel), and
  Alt+D focuses the path. Back and forward toolbar buttons, Alt+Left and
  Alt+Right step through the directories visited. macOS keeps Option for
  composing characters and has no Alt mnemonics.
- `ttk.LabelUnderline` and `ttk.CheckbuttonUnderline` add `-underline` to
  themed labels and checkbuttons.
- Themed entries, comboboxes and spinboxes no longer insert the letter of an
  Alt+key press (Tk's `bind TEntry <Alt-Key> {# nothing}`), except on macOS.
- `ttk.Treeview.Selection` and `See` work right after `Insert` and `Delete`,
  before the idle redisplay.

## v0.3.3 (2026-10-08)

- **The contributor guides are split per area and checked.** `AGENTS.md`
  keeps the build and test commands, the layout and the rules that apply
  everywhere; `widget/AGENTS.md`, `ttk/AGENTS.md`, `platform/AGENTS.md` and
  `demos/AGENTS.md` hold the conventions of each area, and coding agents
  load them when they touch that tree. The `tk-demo-compare` skill lives in
  `.agents/skills/` (reachable as `.claude/skills/` and `.opencode/skills/`),
  where Claude Code, Codex, OpenCode and Cursor find it; its option
  cheatsheet is corrected against the source. `scripts/check_docs.sh`
  (`make check-docs`, part of `make check` and CI) fails when a guide names
  a path, line, make goal or demo count that no longer matches the tree.

## v0.3.1 (2026-10-08)

- `scripts/release.sh` (`make release`) resets its changelog commit when the
  release fails before the tag is created, so a failed run leaves the tree
  as it was.

## v0.3.0 (2026-10-08)

- **Every distance option takes a `screenunit.Length`** (pixels or a
  `screenunit.Distance`): `message.HighlightWidth`, the canvas
  `BorderWidthOpt`, `HighlightWidthOpt`, `OutlineWidth` and the text item's
  `WidthOpt`, `scale.SliderLengthOpt`, `WidthOpt`, `LengthOpt`,
  `panedwindow.SashWidthOpt`, `HandleSizeOpt`, `scrollbar.WidthOpt`,
  `square.SizeOpt`, `text.InsertWidth`, `TagBorderWidth`,
  `ttk.LabelframeBorderWidth`, `ProgressbarLength`, `ColWidth`,
  `ColMinWidth`. Pixel arguments compile as before.
- **ttk options are named alike.** `ButtonStyleOpt`, `CheckbuttonStyleOpt`,
  `EntryStyleOpt`, `FrameStyleOpt`, `MenubuttonStyleOpt` are `ButtonStyle`,
  ...; every themed widget has a `<Widget>Style` option now.
  `ScrollbarOrientOpt` is `ScrollbarOrient`, `ScrollbarCommandOpt` is
  `ScrollbarCommand`, `ColSeparatorOpt` is `ColSeparator`. One
  `ttk.FieldState` (`FieldNormal`, `FieldDisabled`, `FieldReadonly`)
  replaces `EntryState` and `ComboboxState`: `EntryState2("disabled")` is
  `EntryState(ttk.FieldDisabled)`, `ComboboxCbState(ttk.ComboReadonly)` is
  `ComboboxState(ttk.FieldReadonly)`. `EntryValidate` and `SpinboxValidate`
  take a `ValidateMode` (`ttk.ValidateKey`, ...). `ttk.Orient` names the
  orientation type (`Orientation` remains). The notebook has `Configure`,
  `NotebookStyle`, and `TabConfigure(index, TabText, TabState,
  TabUnderline, TabPadding...)` (additive).
- **The classic entry and spinbox edit with `Insert(index, s)` and
  `Delete(first, last)`**, character indexes with the end exclusive as in
  Tk; `InsertChars` and `DeleteChars(index, count)` are gone.
- **Widget state is read through methods.** `Destroyed` is a method on
  `widget.Base` and `ttk.TtkWidget` (`MarkDestroyed` sets it); `NeedRedraw`
  and the entries' `HasFocus`/`CursorOn` are no longer exported; the button
  family's focus is `Focused()`/`SetFocused`. The `Anchor` fields of
  `ttk.Button` and `ttk.Label`, which did nothing, are gone.
- **`widget.AppContext` is narrower**: `Root()` (was `Window()`),
  `Dispatcher`, `FocusManager`, `Clipboard`, the `Resources` and the
  `Scheduler`. `Server()`, `RegisterCloseHandler`, `UnregisterCloseHandler`
  and the self-returning `AppContext()` are gone from it (`*takigo.App`
  keeps the methods); a widget reaches the server through its window.
- **Renamed**: `listbox.GetItems` is `Items`, `text.GetSelection` is
  `SelectedText`, `WmInfo.GetState` is `State`; `wm.ParseGeometry` returns a
  `wm.Geometry`; `grid.Relative` returns an exported `*RelativeWidget`;
  `window.WmInfo` (the interface) is `window.WmHooks`. The setters
  `SetText`, `SetImage`, `SetJustify`, `SetWrapMode`, `SetPadX`, `SetPadY`
  return `Configure`'s error.
- **Removed**: `widget.AnchorText`, `geometry.UsableWidth`, `UsableHeight`,
  `SetInternalBorderUniform`, `draw.FillRect`, `StrokeRect`, `DrawLines`,
  `window.Window.ConfigureCallback` (use `OnConfigure`).
- **The `selection` and `widget/square` packages moved**: X selections and
  the clipboard are an internal package behind `App.Clipboard`; the square
  widget of `tkSquare.c`, the example of a custom widget, is
  `demos/square/square`. Drag and drop lives in `internal/xdnd`;
  `takigo.Drop`, `DragData`, `App.OnDrop` and `App.StartDrag` are unchanged.
- **`ttk.ParsePadding` and `Notebook.SetPanePadding` return an error** for a
  bad distance (wrapping `screenunit.ErrBadDistance`) instead of reading it
  as 0.
- **Canvas text item indexes count characters**, as Tk's do, not bytes:
  `TextItem.InsertText`, `DeleteChars`, `SetCursorPos` and the canvas
  `Insert`, `Dchars`, `ICursor` no longer split a multi-byte character;
  `Dchars` deletes through its last index inclusive, as Tk's `dchars`.
  `TextItem.CharCount` and `CursorIndex` are new.
- **`window.Display.WMDeleteWindow` is gone**; the `wm` package owns the
  protocol atoms.
- `WmInfo.SetGrid` / `UnsetGrid` port `Tk_SetGrid`; the text widget's
  `-setgrid` goes through them, so it no longer fights the window manager
  hints `wm` writes (`platform.SizeHints` gains `BaseWidth`, `BaseHeight`
  and `PBaseSize`) (additive).
- Fixed: hiding a notebook pane, a toplevel, an embedded text or canvas
  window ran no unmap hooks, so content placed `-in` it from elsewhere
  stayed on screen; drop handlers and a menubar's toplevel handler
  outlived their windows; the ttk spinbox and combobox drew the selection
  and cursor in fixed colours (wrong in the dark theme); a `busy` overlay
  was destroyed twice when its window went first; frames and canvases ran
  the place manager twice per resize.
- **The `widget/entryutil` and `ttk/entrytext` packages are gone**: the
  helpers live in internal packages now. The classic `entry` and `spinbox`
  share one editing core: their `Text []rune`, `ImeMark` and the methods
  `Get`, `Set`, `Insert`, `Delete`, `HasSelection`, `SelectedText`,
  `Prospective`, `MoveCursor`, `ExtendTo` are new (additive); the spinbox
  gained the entry's Control and clipboard key bindings.
- `checkbutton` and `radiobutton` gained `-compound`, `-width` (both),
  `-height`, `-wraplength`, `-justify` and `-selectimage` (radiobutton),
  `label` gained `State`; the button draws disabled text in the disabled
  foreground, the `-underline` character is underlined, and a push button's
  content shifts with its relief as in Tk (additive, visual).
- The pack, grid and place managers share their container plumbing
  (`geometry.Registry`, `geometry.PlaceContent`, `geometry.HasForeign`):
  creating a container's state with its hooks, dropping it with the window,
  and keeping `-in` content mapped and placed with its container (additive).
- `docs/options.md` lists every widget option with the Tk option it stands
  for (`scripts/options_doc.py` regenerates it); the widget packages have
  `Example` functions (additive).
- `demos/busy` shows the `busy` package (additive). The test programs under
  `cmd/` are gone, each overlapped by a demo; the comparison tools moved to
  `internal/cmd/`.

## v0.2.0 (2026-10-07)

v0.1.0 is the last version with the original, Tk-shaped API. The changes
below are breaking unless marked otherwise; each lists what to change.

- **The module path is `github.com/takigo/takigo`** (it was
  `github.com/msorc/takigo`): rewrite the imports.

### Options and errors

- **Distances are typed.** A distance option takes pixels (`int`,
  `float64`) or a `screenunit.Distance`; a string no longer compiles.
  `pack.PadY("1.5p")` becomes `pack.PadY(screenunit.Pt(1.5))`; `"2m"`,
  `"1c"`, `"0.5i"` become `Mm(2)`, `Cm(1)`, `In(0.5)`.
  `screenunit.Px("3p")` becomes `screenunit.Pt(3).Pixels()`, and
  `screenunit.Float("2c")` becomes `screenunit.Cm(2).Float()`.
  `screenunit.Parse` reads Tk's string form and returns an error.
  The text tag options `TagOffsetStr`, `TagLMargin1Str`, ... are merged into
  `TagOffset`, `TagLMargin1`, ...
- **`Configure` returns an error.** An option that cannot be applied (an
  unknown colour or font) keeps the previous value and is reported:
  `errors.Is(err, color.ErrUnknown)`, `font.ErrNotFound`. In a constructor
  the failure goes to the App's logger (`takigo.WithLogger`, default
  `slog.Default()`), no longer to package `log`.
- **Colours and fonts can be values.** Colour options also take
  `color.RGB(r, g, b)` and `color.RGBA(r, g, b, a)`; font options also take
  `font.Attributes`. Names and descriptors still work.
- **`pack.Pack` and `grid.Grid` return an error** (`pack.ErrNotPacked`,
  `grid.ErrBadIndex`) instead of logging.
- **The `ButtonText`-style aliases are gone** from the classic widget
  packages: use `button.Text`, `label.Text`, ...
- **One set of enums.** `option.Orient`, `option.Side`, `option.Direction`
  and `option.Sticky` replace the per-package types; the package names
  (`scale.Vertical`, `pack.Top`, `grid.StickE`) remain as aliases.
  `grid.Sticky` takes an `option.Sticky`, not an `int`.
  `Window.SetCursor` takes a `cursor.Shape`: drop the `uint(...)` cast.

### Widgets

- **Canvas item IDs are `canvas.ItemID`**, and item methods take an ID or a
  tag string directly: `c.Move(id, dx, dy)` instead of
  `c.Move(fmt.Sprintf("%d", id), dx, dy)`.
- **Text positions** are a `text.Index` or an index expression string.
  `Insert`, `Delete`, `See`, `MarkSet`, `TagAdd`, `TagRemove`,
  `WindowCreate` and `ImageCreate` return `text.ErrBadIndex` for a bad
  index; `EndIndex` returns an `Index`; `Index(spec)` resolves an expression.
- **Scrollbar commands** are `func(widget.ScrollRequest)`. Replace the
  closure decoding `("scroll", n, "units")` with `widget.ScrollY(w)` or
  `widget.ScrollX(w)`.
- **Mouse wheel.** The wheel arrives as `event.MouseWheelType` with
  `ev.Delta` (120 per notch, positive up; `ShiftMask` for a horizontal
  wheel), as in Tk 9. Buttons 4-7 no longer arrive as button presses; bind
  `<MouseWheel>` instead of `<Button-4>`.
- `checkbutton.BoolVar` links a `Variable[bool]` (additive).
- A widget name may be empty (one is generated), and a name a sibling
  already has is renamed with a warning.

### Bindings

- `App.BindEng()` is `App.Bind()`.
- `bind.EventData` has `Event *event.Event` and `Window`; the `RawEvent any`
  field and its type assertion are gone.
- `Engine.BindWindow(w, seq, handler)` binds a widget without its path name.
  Sequences can be built instead of parsed: `bind.Key`, `bind.Button`,
  `bind.On`, `bind.Virtual` (additive).

### Rendering

- **Canvas shapes are anti-aliased by default.** Axis-aligned geometry is
  unchanged to the pixel; slanted and curved edges are smooth.
  `canvas.Antialias(false)` restores the old drawing for one canvas;
  `takigo.Classic()` or `TAKIGO_CLASSIC=1` for a whole App.
- Canvas fills and outlines can be translucent (`color.RGBA`).

### New

- `ttk.UseTheme(app, name)` gives one App a theme and re-themes its widgets;
  `ttk/darktheme` adds a dark theme; `appearance.System()` /
  `App.Appearance()` report the desktop's light/dark preference and
  `ttk.UseSystemTheme` follows it.
- `takigo.UseAppearance(appearance.Dark)` and
  `takigo.FollowSystemAppearance()` give an App a dark look: classic widgets
  start from `widget.DarkPalette` and themed widgets use the `dark` theme
  when it is imported. A widget reads its palette when created, so this is
  chosen at start-up, not switched at run time.
- `WmInfo.SetIconPhoto` / `toplevel.IconPhoto` set the window icon.
- `systray.Notify` shows a desktop notification.
- Drag and drop with other applications (XDND, on X11 desktops):
  `App.OnDrop(w, handler)` receives dropped files and text, and
  `App.StartDrag(w, data, done)` drags them out.
- `App.SetClipboardImage` / `App.ClipboardImage` copy and paste images
  (between applications on X11).
- `App.RunContext(ctx)`; `dialog.WithContext(ctx, parent)` cancels a modal
  dialog.
- `App.Lookup(path)`, `Window.Lookup`, `Window.Descendants`,
  `Canvas.Items` (iterators).
- JPEG photos decode; `image.NewPhotoFramesFromGIF` loads animated GIFs.
- `widget.Resources` and `widget.Scheduler`, the two halves of `AppContext`.
- `takigo.Version()` reports the takigo version a program was built with,
  from the build info.

### Removed

- The unused packages `config`, `gc` and `widget/editutil`, and the
  `widget.BindEngine` interface.

## v0.1.0 (2026-10-01)

Baseline with the original, Tk-shaped API, under the module path
`github.com/msorc/takigo`. Not published to the module proxy.
