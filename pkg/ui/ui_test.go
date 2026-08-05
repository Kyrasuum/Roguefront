package ui

import "testing"

type boundsProbe struct {
	natural    Size
	bounds     Rect
	fillWidth  bool
	fillHeight bool
}

func (p *boundsProbe) measure(*layoutContext) Size                    { return p.natural }
func (p *boundsProbe) layout(_ *layoutContext, bounds Rect, _ string) { p.bounds = bounds }
func (p *boundsProbe) fillsWidth() bool                               { return p.fillWidth }
func (p *boundsProbe) fillsHeight() bool                              { return p.fillHeight }

func firstFillWithColor(commands []Command, target interface {
	RGBA() (uint32, uint32, uint32, uint32)
}) (Command, bool) {
	tr, tg, tb, ta := target.RGBA()
	for _, command := range commands {
		if command.Kind != CommandFillRect {
			continue
		}
		cr, cg, cb, ca := command.Color.RGBA()
		if cr == tr && cg == tg && cb == tb && ca == ta {
			return command, true
		}
	}
	return Command{}, false
}

func TestSingleWindowLayoutProducesExpectedCommands(t *testing.T) {
	gui := New()
	gui.Update(320, 200, InputState{},
		SingleWindow().Layout(
			Label("Hello"),
			Row(Button("A"), Button("B")),
		),
	)

	commands := gui.Commands()
	if len(commands) == 0 {
		t.Fatal("layout produced no draw commands")
	}

	if commands[0].Kind != CommandFillRect || commands[0].Rect != (Rect{W: 320, H: 200}) {
		t.Fatalf("unexpected root command: %#v", commands[0])
	}

	// Label is at padding (8, 8), row starts after a 16px label and 4px spacing.
	firstButton, found := firstFillWithColor(commands, gui.theme.Button)
	if !found {
		t.Fatal("missing button fill command")
	}
	want := Rect{X: 8, Y: 28, W: 60, H: 22}
	if firstButton.Rect != want {
		t.Fatalf("first button bounds = %#v, want %#v", firstButton.Rect, want)
	}
}

func TestButtonClickFiresOnReleaseInside(t *testing.T) {
	gui := New()
	clicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Button("Click").ID("click").OnClick(func() { clicks++ }),
		)
	}

	inside := Point{X: 12, Y: 12}
	gui.Update(200, 100, InputState{
		Cursor:         inside,
		PointerDown:    true,
		PointerPressed: true,
	}, build())
	if clicks != 0 {
		t.Fatalf("click fired on press; got %d", clicks)
	}
	if !gui.WantsPointer() {
		t.Fatal("UI should want pointer while button is active")
	}

	gui.Update(200, 100, InputState{
		Cursor:          inside,
		PointerReleased: true,
	}, build())
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
}

func TestButtonDoesNotClickWhenReleasedOutside(t *testing.T) {
	gui := New()
	clicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Button("Click").OnClick(func() { clicks++ }),
		)
	}

	gui.Update(200, 100, InputState{
		Cursor:         Point{X: 12, Y: 12},
		PointerDown:    true,
		PointerPressed: true,
	}, build())
	gui.Update(200, 100, InputState{
		Cursor:          Point{X: 180, Y: 80},
		PointerReleased: true,
	}, build())

	if clicks != 0 {
		t.Fatalf("clicks = %d, want 0", clicks)
	}
}

func clickAt(gui *UI, width, height int, point Point, build func() Widget) {
	gui.Update(width, height, InputState{
		Cursor:         point,
		PointerDown:    true,
		PointerPressed: true,
	}, build())
	gui.Update(width, height, InputState{
		Cursor:          point,
		PointerReleased: true,
	}, build())
}

func TestOverlayOnlyTopmostButtonReceivesClick(t *testing.T) {
	gui := New()
	bottomClicks := 0
	topClicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Overlay(
				Button("Bottom").ID("bottom").Size(120, 40).OnClick(func() { bottomClicks++ }),
				Button("Top").ID("top").Size(120, 40).OnClick(func() { topClicks++ }),
			),
		)
	}

	clickAt(gui, 240, 160, Point{X: 20, Y: 20}, build)
	if bottomClicks != 0 {
		t.Fatalf("bottom button received %d click(s), want 0", bottomClicks)
	}
	if topClicks != 1 {
		t.Fatalf("top button received %d click(s), want 1", topClicks)
	}
}

func TestPopupPanelBlocksUnderlyingButton(t *testing.T) {
	gui := New()
	open := true
	bottomClicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Button("Behind popup").ID("behind").Size(200, 100).OnClick(func() { bottomClicks++ }),
			Popup(&open).ID("popup").At(8, 8).Size(120, 80).Closable(false),
		)
	}

	// This point is inside the popup panel but not inside popup content.
	clickAt(gui, 240, 160, Point{X: 100, Y: 70}, build)
	if bottomClicks != 0 {
		t.Fatalf("underlying button received %d click(s), want 0", bottomClicks)
	}
}

func TestPopupButtonWinsOverUnderlyingButton(t *testing.T) {
	gui := New()
	open := true
	bottomClicks := 0
	popupClicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Button("Behind popup").ID("behind").Size(200, 100).OnClick(func() { bottomClicks++ }),
			Popup(&open).ID("popup").At(8, 8).Size(140, 90).Closable(false).Layout(
				Button("Popup action").ID("action").OnClick(func() { popupClicks++ }),
			),
		)
	}

	clickAt(gui, 240, 160, Point{X: 20, Y: 20}, build)
	if bottomClicks != 0 {
		t.Fatalf("underlying button received %d click(s), want 0", bottomClicks)
	}
	if popupClicks != 1 {
		t.Fatalf("popup button received %d click(s), want 1", popupClicks)
	}
}

func TestModalBackdropBlocksUnderlyingButton(t *testing.T) {
	gui := New()
	open := true
	bottomClicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Button("Behind modal").ID("behind").Size(200, 100).OnClick(func() { bottomClicks++ }),
			Modal(&open).ID("modal").Size(100, 70).Closable(false),
		)
	}

	// The centered modal does not cover this point, but its backdrop does.
	clickAt(gui, 300, 200, Point{X: 20, Y: 20}, build)
	if bottomClicks != 0 {
		t.Fatalf("underlying button received %d click(s), want 0", bottomClicks)
	}
	if !gui.WantsPointer() {
		t.Fatal("modal backdrop should capture pointer input")
	}
}

func TestModalClearsUnderlyingKeyboardFocus(t *testing.T) {
	gui := New()
	value := ""
	open := false
	build := func() Widget {
		return SingleWindow().Layout(
			TextInput("", &value).ID("field").Width(120),
			Modal(&open).ID("modal").Size(100, 70).Closable(false),
		)
	}

	clickAt(gui, 240, 160, Point{X: 20, Y: 15}, build)
	if !gui.WantsKeyboard() {
		t.Fatal("text input should own keyboard focus before modal opens")
	}

	open = true
	gui.Update(240, 160, InputState{TypedRunes: []rune{'x'}}, build())
	if value != "" {
		t.Fatalf("underlying text input changed to %q while modal was open", value)
	}
	if gui.WantsKeyboard() {
		t.Fatal("underlying keyboard focus should be cleared by modal")
	}
}

func TestScrollAreaClipsChildHitRegions(t *testing.T) {
	gui := New()
	offset := 0
	clicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			ScrollArea(30, &offset,
				Column(
					Spacer(40),
					Button("Outside clip").ID("outside").OnClick(func() { clicks++ }),
				),
			).Width(120),
		)
	}

	// The button is laid out below the scroll viewport and must not be clickable.
	clickAt(gui, 200, 120, Point{X: 20, Y: 55}, build)
	if clicks != 0 {
		t.Fatalf("clipped child received %d click(s), want 0", clicks)
	}
}

func TestScrollAreaChildButtonRemainsTopmost(t *testing.T) {
	gui := New()
	offset := 0
	clicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			ScrollArea(40, &offset,
				Button("Inside").ID("inside").Size(100, 22).OnClick(func() { clicks++ }),
			).ID("scroll").Width(120),
		)
	}

	clickAt(gui, 200, 120, Point{X: 20, Y: 18}, build)
	if clicks != 1 {
		t.Fatalf("scroll child received %d click(s), want 1", clicks)
	}
}

func TestScrollAreaObservesWheelOverChild(t *testing.T) {
	gui := New()
	offset := 0
	build := func() Widget {
		return SingleWindow().Layout(
			ScrollArea(30, &offset,
				Column(
					Button("Inside").ID("inside").Size(100, 22),
					Spacer(80),
				),
			).ID("scroll").Width(120),
		)
	}

	gui.Update(200, 120, InputState{Cursor: Point{X: 20, Y: 18}, ScrollY: -1}, build())
	if offset <= 0 {
		t.Fatalf("scroll offset = %d, want > 0", offset)
	}
}

func TestNestedPopupIsQueuedAboveEntireUI(t *testing.T) {
	gui := New()
	open := true
	bottomClicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Panel().Layout(
				Button("Behind nested popup").ID("behind").Size(180, 90).OnClick(func() { bottomClicks++ }),
				Popup(&open).ID("nested-popup").At(8, 8).Size(120, 80).Closable(false),
			),
		)
	}

	clickAt(gui, 240, 160, Point{X: 100, Y: 70}, build)
	if bottomClicks != 0 {
		t.Fatalf("underlying button received %d click(s), want 0", bottomClicks)
	}
}

func TestPanelBlankSpaceBlocksUnderlyingButton(t *testing.T) {
	gui := New()
	bottomClicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Overlay(
				Button("Behind panel").ID("behind").Size(160, 80).OnClick(func() { bottomClicks++ }),
				Panel().ID("top-panel").Size(120, 70),
			),
		)
	}

	clickAt(gui, 220, 140, Point{X: 30, Y: 30}, build)
	if bottomClicks != 0 {
		t.Fatalf("underlying button received %d click(s), want 0", bottomClicks)
	}
}

func TestPanelChildRemainsClickable(t *testing.T) {
	gui := New()
	clicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Panel().ID("panel").Size(140, 70).Layout(
				Button("Child").ID("child").OnClick(func() { clicks++ }),
			),
		)
	}

	clickAt(gui, 220, 140, Point{X: 20, Y: 20}, build)
	if clicks != 1 {
		t.Fatalf("panel child received %d click(s), want 1", clicks)
	}
}

func TestWrappedLabelExpandsFixedWidthPanelHeight(t *testing.T) {
	gui := New()
	gui.Update(320, 240, InputState{},
		SingleWindow().Layout(
			Panel().Width(80).Layout(
				Label("alpha beta gamma delta epsilon").Wrap(),
			),
		),
	)

	commands := gui.Commands()
	panelCommand, found := firstFillWithColor(commands, gui.theme.PanelBG)
	if !found {
		t.Fatalf("missing panel fill command: %#v", commands)
	}
	panel := panelCommand.Rect
	oneLineHeight := gui.theme.TextHeight + gui.theme.Padding*2
	if panel.H <= oneLineHeight {
		t.Fatalf("wrapped panel height = %d, want greater than one-line height %d", panel.H, oneLineHeight)
	}

	textCommands := 0
	for _, command := range commands {
		if command.Kind != CommandText {
			continue
		}
		textCommands++
		if command.Rect.X < panel.X || command.Rect.X+command.Rect.W > panel.X+panel.W {
			t.Fatalf("text clip %#v escapes panel %#v", command.Rect, panel)
		}
	}
	if textCommands < 2 {
		t.Fatalf("wrapped text produced %d line command(s), want at least 2", textCommands)
	}
}

func TestEllipsisLabelFitsParentWidth(t *testing.T) {
	gui := New()
	gui.Update(80, 80, InputState{},
		SingleWindow().Layout(
			Label("This label is much too long").Ellipsis(),
		),
	)

	var text Command
	found := false
	for _, command := range gui.Commands() {
		if command.Kind == CommandText {
			text = command
			found = true
			break
		}
	}
	if !found {
		t.Fatal("missing text command")
	}
	if text.Text == "" || []rune(text.Text)[len([]rune(text.Text))-1] != '…' {
		t.Fatalf("ellipsized text = %q, want suffix …", text.Text)
	}
	if textLineWidth(text.Text, gui.theme.GlyphWidth) > text.Rect.W {
		t.Fatalf("text width %d exceeds clip width %d", textLineWidth(text.Text, gui.theme.GlyphWidth), text.Rect.W)
	}
}

func TestAutoSizedPanelExpandsForNaturalText(t *testing.T) {
	gui := New()
	value := "natural width"
	gui.Update(400, 120, InputState{},
		SingleWindow().Layout(
			Panel(Label(value)),
		),
	)

	panelCommand, found := firstFillWithColor(gui.Commands(), gui.theme.PanelBG)
	if !found {
		t.Fatal("missing panel fill command")
	}
	panel := panelCommand.Rect
	want := textLineWidth(value, gui.theme.GlyphWidth) + gui.theme.Padding*2
	if panel.W != want {
		t.Fatalf("auto panel width = %d, want %d", panel.W, want)
	}
}

func TestWrappedTextCanScrollInsideViewport(t *testing.T) {
	gui := New()
	offset := 0
	build := func() Widget {
		return SingleWindow().Layout(
			ScrollArea(32, &offset,
				Label("one two three four five six seven eight nine ten").Wrap(),
			).Width(72),
		)
	}

	gui.Update(160, 100, InputState{
		Cursor:  Point{X: 20, Y: 20},
		ScrollY: -1,
	}, build())
	if offset <= 0 {
		t.Fatalf("wrapped text scroll offset = %d, want positive", offset)
	}

	foundClip := false
	for _, command := range gui.Commands() {
		if command.Kind == CommandPushClip && command.Rect.H == 32 {
			foundClip = true
			break
		}
	}
	if !foundClip {
		t.Fatal("scroll area did not emit a 32px clipping viewport")
	}
}

func TestButtonTextIsEllipsizedWithinFixedBounds(t *testing.T) {
	gui := New()
	gui.Update(160, 80, InputState{},
		SingleWindow().Layout(
			Button("A very long action name").Size(60, 22),
		),
	)

	var text Command
	for _, command := range gui.Commands() {
		if command.Kind == CommandText {
			text = command
			break
		}
	}
	if text.Text == "" || []rune(text.Text)[len([]rune(text.Text))-1] != '…' {
		t.Fatalf("button text = %q, want ellipsis", text.Text)
	}
	if textLineWidth(text.Text, gui.theme.GlyphWidth) > text.Rect.W {
		t.Fatalf("button text width %d exceeds clip width %d", textLineWidth(text.Text, gui.theme.GlyphWidth), text.Rect.W)
	}
}

func TestFixedPanelClipsOverflowingChildInteraction(t *testing.T) {
	gui := New()
	clicks := 0
	build := func() Widget {
		return SingleWindow().Layout(
			Panel().Size(100, 40).Layout(
				Spacer(50),
				Button("Outside").OnClick(func() { clicks++ }),
			),
		)
	}

	clickAt(gui, 200, 120, Point{X: 20, Y: 75}, build)
	if clicks != 0 {
		t.Fatalf("overflowing panel child received %d click(s), want 0", clicks)
	}
}

func TestShortWrappedLabelDoesNotForceParentToMaximumWidth(t *testing.T) {
	gui := New()
	value := "short"
	gui.Update(400, 120, InputState{},
		SingleWindow().Layout(
			Panel(Label(value).Wrap()),
		),
	)

	panelCommand, found := firstFillWithColor(gui.Commands(), gui.theme.PanelBG)
	if !found {
		t.Fatal("missing panel fill command")
	}
	panel := panelCommand.Rect
	want := textLineWidth(value, gui.theme.GlyphWidth) + gui.theme.Padding*2
	if panel.W != want {
		t.Fatalf("short wrapped panel width = %d, want natural width %d", panel.W, want)
	}
}

func TestTextInputEllipsizesAndKeepsFocusedCaretVisible(t *testing.T) {
	gui := New()
	value := "abcdefghijklmnop"
	build := func() Widget {
		return SingleWindow().Layout(
			TextInput("", &value).ID("field").Width(48),
		)
	}

	gui.Update(120, 80, InputState{}, build())
	var unfocused string
	for _, command := range gui.Commands() {
		if command.Kind == CommandText {
			unfocused = command.Text
			break
		}
	}
	if unfocused == "" || []rune(unfocused)[len([]rune(unfocused))-1] != '…' {
		t.Fatalf("unfocused input text = %q, want ellipsis", unfocused)
	}

	clickAt(gui, 120, 80, Point{X: 20, Y: 15}, build)
	var focused string
	for _, command := range gui.Commands() {
		if command.Kind == CommandText {
			focused = command.Text
			break
		}
	}
	if focused == "" || []rune(focused)[len([]rune(focused))-1] != '|' {
		t.Fatalf("focused input text = %q, want visible trailing caret", focused)
	}
	if focused[0] == 'a' {
		t.Fatalf("focused input did not horizontally scroll: %q", focused)
	}
}

func TestRootColumnFillsAvailableHeight(t *testing.T) {
	gui := New()
	probe := &boundsProbe{natural: Size{W: 10, H: 10}, fillHeight: true}
	gui.Update(200, 100, InputState{},
		SingleWindow().Layout(
			Column(probe),
		),
	)

	want := 100 - gui.theme.Padding*2
	if probe.bounds.H != want {
		t.Fatalf("root column child height = %d, want %d", probe.bounds.H, want)
	}
}

func TestRootRowFillsAvailableWidth(t *testing.T) {
	gui := New()
	probe := &boundsProbe{natural: Size{W: 10, H: 10}, fillWidth: true}
	gui.Update(200, 100, InputState{},
		SingleWindow().Layout(
			Row(probe),
		),
	)

	want := 200 - gui.theme.Padding*2
	if probe.bounds.W != want {
		t.Fatalf("root row child width = %d, want %d", probe.bounds.W, want)
	}
}

func TestRowWrapsWhenWidthIsConstrained(t *testing.T) {
	gui := New()
	first := &boundsProbe{natural: Size{W: 60, H: 22}}
	second := &boundsProbe{natural: Size{W: 60, H: 22}}
	third := &boundsProbe{natural: Size{W: 60, H: 22}}
	gui.Update(140, 100, InputState{},
		SingleWindow().Layout(
			Row(first, second, third),
		),
	)

	if first.bounds.Y != second.bounds.Y {
		t.Fatalf("first two row children did not share a line: %v and %v", first.bounds, second.bounds)
	}
	if third.bounds.Y <= first.bounds.Y {
		t.Fatalf("third row child did not wrap: first=%v third=%v", first.bounds, third.bounds)
	}
}

func TestRowNoWrapAllowsHorizontalOverflow(t *testing.T) {
	gui := New()
	first := &boundsProbe{natural: Size{W: 60, H: 22}}
	second := &boundsProbe{natural: Size{W: 60, H: 22}}
	third := &boundsProbe{natural: Size{W: 60, H: 22}}
	gui.Update(140, 100, InputState{},
		SingleWindow().Layout(
			Row(first, second, third).NoWrap(),
		),
	)

	if first.bounds.Y != third.bounds.Y {
		t.Fatalf("NoWrap row changed lines: first=%v third=%v", first.bounds, third.bounds)
	}
	viewportRight := 140 - gui.theme.Padding
	if third.bounds.X+third.bounds.W <= viewportRight {
		t.Fatalf("NoWrap row did not overflow horizontally: third=%v viewportRight=%d", third.bounds, viewportRight)
	}
}

func TestColumnWrapsWhenHeightIsConstrained(t *testing.T) {
	gui := New()
	first := &boundsProbe{natural: Size{W: 20, H: 22}}
	second := &boundsProbe{natural: Size{W: 20, H: 22}}
	third := &boundsProbe{natural: Size{W: 20, H: 22}}
	gui.Update(220, 120, InputState{},
		SingleWindow().Layout(
			Sized(140, 48, Column(first, second, third)),
		),
	)

	if first.bounds.X != second.bounds.X {
		t.Fatalf("first two column children did not share a column: %v and %v", first.bounds, second.bounds)
	}
	if third.bounds.X <= first.bounds.X {
		t.Fatalf("third column child did not wrap: first=%v third=%v", first.bounds, third.bounds)
	}
}

func TestColumnNoWrapAllowsVerticalOverflow(t *testing.T) {
	gui := New()
	first := &boundsProbe{natural: Size{W: 20, H: 22}}
	second := &boundsProbe{natural: Size{W: 20, H: 22}}
	third := &boundsProbe{natural: Size{W: 20, H: 22}}
	gui.Update(220, 120, InputState{},
		SingleWindow().Layout(
			Sized(140, 48, Column(first, second, third).NoWrap()),
		),
	)

	if first.bounds.X != third.bounds.X {
		t.Fatalf("NoWrap column changed columns: first=%v third=%v", first.bounds, third.bounds)
	}
	if third.bounds.Y+third.bounds.H <= first.bounds.Y+48 {
		t.Fatalf("NoWrap column did not overflow vertically: first=%v third=%v", first.bounds, third.bounds)
	}
}

func TestSingleWindowAutomaticallyScrollsOverflowingPage(t *testing.T) {
	gui := New()
	offset := Point{}
	build := func() Widget {
		return SingleWindow().ScrollOffset(&offset).Layout(
			Column(
				Label("Top"),
				Spacer(120),
				Button("Bottom"),
			).NoWrap(),
		)
	}

	gui.Update(140, 90, InputState{Cursor: Point{X: 20, Y: 20}, ScrollY: -1}, build())
	if offset.Y <= 0 {
		t.Fatalf("page scroll offset = %d, want positive", offset.Y)
	}

	foundTrack := false
	for _, command := range gui.Commands() {
		if command.Kind == CommandFillRect && command.Color == gui.theme.ProgressBG && command.Rect.W == gui.theme.ScrollbarSize {
			foundTrack = true
			break
		}
	}
	if !foundTrack {
		t.Fatal("overflowing page did not render a vertical scrollbar")
	}
}

func TestSingleWindowNoScrollDisablesAutomaticPageScrolling(t *testing.T) {
	gui := New()
	offset := Point{Y: 40}
	build := func() Widget {
		return SingleWindow().NoScroll().ScrollOffset(&offset).Layout(
			Column(Spacer(160), Button("Bottom")).NoWrap(),
		)
	}

	gui.Update(140, 90, InputState{Cursor: Point{X: 20, Y: 20}, ScrollY: -1}, build())
	if offset != (Point{}) {
		t.Fatalf("disabled page scroll retained offset %v, want zero", offset)
	}
}

func TestFitWidthKeepsRowAtNaturalWidth(t *testing.T) {
	gui := New()
	probe := &boundsProbe{natural: Size{W: 10, H: 10}, fillWidth: true}
	gui.Update(200, 100, InputState{},
		SingleWindow().Layout(
			Row(probe).FitWidth(),
		),
	)
	if probe.bounds.W != 10 {
		t.Fatalf("fit-width row child width = %d, want 10", probe.bounds.W)
	}
}

func TestRowInsideRootColumnFillsScreenWidth(t *testing.T) {
	gui := New()
	probe := &boundsProbe{natural: Size{W: 10, H: 10}, fillWidth: true}
	gui.Update(200, 100, InputState{},
		SingleWindow().Layout(
			Column(
				Row(probe),
			),
		),
	)

	want := 200 - gui.theme.Padding*2
	if probe.bounds.W != want {
		t.Fatalf("row nested in root column width = %d, want %d", probe.bounds.W, want)
	}
}

func TestScrolledPageChildRemainsClickable(t *testing.T) {
	gui := New()
	offset := Point{Y: 1 << 20}
	clicks := 0
	build := func() Widget {
		return SingleWindow().ScrollOffset(&offset).Layout(
			Column(
				Label("Top"),
				Spacer(80),
				Button("Bottom").ID("bottom").OnClick(func() { clicks++ }),
			).NoWrap(),
		)
	}

	gui.Update(140, 90, InputState{}, build())
	button, found := firstFillWithColor(gui.Commands(), gui.theme.Button)
	if !found {
		t.Fatal("missing scrolled button draw command")
	}
	point := Point{X: button.Rect.X + button.Rect.W/2, Y: button.Rect.Y + button.Rect.H/2}
	clickAt(gui, 140, 90, point, build)
	if clicks != 1 {
		t.Fatalf("scrolled button clicks = %d, want 1", clicks)
	}
}

func TestSingleWindowShiftWheelScrollsHorizontalOverflow(t *testing.T) {
	gui := New()
	offset := Point{}
	build := func() Widget {
		return SingleWindow().ScrollOffset(&offset).Layout(
			Row(
				Sized(80, 22, Label("One")),
				Sized(80, 22, Label("Two")),
				Sized(80, 22, Label("Three")),
			).NoWrap(),
		)
	}

	gui.Update(140, 90, InputState{
		Cursor:    Point{X: 20, Y: 20},
		ScrollY:   -1,
		ShiftDown: true,
	}, build())
	if offset.X <= 0 {
		t.Fatalf("horizontal page scroll offset = %d, want positive", offset.X)
	}
}

func TestSingleWindowScrollbarTrackCanBeDragged(t *testing.T) {
	gui := New()
	offset := Point{}
	build := func() Widget {
		return SingleWindow().ScrollOffset(&offset).Layout(
			Column(
				Label("Top"),
				Spacer(180),
				Button("Bottom"),
			).NoWrap(),
		)
	}

	gui.Update(140, 90, InputState{}, build())
	var track Rect
	for _, command := range gui.Commands() {
		if command.Kind == CommandFillRect && command.Color == gui.theme.ProgressBG && command.Rect.W == gui.theme.ScrollbarSize {
			track = command.Rect
			break
		}
	}
	if track.W == 0 || track.H == 0 {
		t.Fatal("missing vertical scrollbar track")
	}

	gui.Update(140, 90, InputState{
		Cursor:         Point{X: track.X + track.W/2, Y: track.Y + track.H - 1},
		PointerDown:    true,
		PointerPressed: true,
	}, build())
	if offset.Y <= 0 {
		t.Fatalf("dragging scrollbar left offset at %d, want positive", offset.Y)
	}
}
