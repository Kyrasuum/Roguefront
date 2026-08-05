package ui

import "testing"

func TestSingleWindowLayoutProducesExpectedCommands(t *testing.T) {
	gui := New()
	gui.Update(320, 200, InputState{},
		SingleWindow().Layout(
			Label("Hello"),
			Row(Button("A"), Button("B")),
		),
	)

	commands := gui.Commands()
	if len(commands) != 8 {
		t.Fatalf("got %d commands, want 8", len(commands))
	}

	if commands[0].Kind != CommandFillRect || commands[0].Rect != (Rect{W: 320, H: 200}) {
		t.Fatalf("unexpected root command: %#v", commands[0])
	}

	// Label is at padding (8, 8), row starts after a 16px label and 4px spacing.
	firstButton := commands[2]
	if firstButton.Kind != CommandFillRect {
		t.Fatalf("command 2 is %v, want fill rect", firstButton.Kind)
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
	if len(commands) < 2 || commands[1].Kind != CommandFillRect {
		t.Fatalf("missing panel fill command: %#v", commands)
	}
	panel := commands[1].Rect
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

	panel := gui.Commands()[1].Rect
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

	panel := gui.Commands()[1].Rect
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
