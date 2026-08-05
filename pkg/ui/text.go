package ui

import (
	"image/color"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TextOverflow controls how a Label behaves when its text is wider than the
// width supplied by its parent.
type TextOverflow uint8

const (
	// TextOverflowExpand keeps the text at its natural size. Auto-sized parents
	// expand to fit it. If an ancestor imposes a smaller hard bound, rendering is
	// clipped to that bound rather than leaking outside it.
	TextOverflowExpand TextOverflow = iota
	// TextOverflowWrap wraps at word boundaries and expands the label vertically.
	TextOverflowWrap
	// TextOverflowEllipsis keeps one line and replaces the hidden suffix with ….
	TextOverflowEllipsis
)

func textRuneCapacity(width, glyphWidth int) int {
	if width <= 0 || glyphWidth <= 0 {
		return 0
	}
	return width / glyphWidth
}

func textLineWidth(value string, glyphWidth int) int {
	return utf8.RuneCountInString(value) * glyphWidth
}

func naturalTextLines(value string) []string {
	// strings.Split intentionally preserves empty lines.
	return strings.Split(value, "\n")
}

func singleLineText(value string) string {
	return strings.Join(strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r'
	}), " ")
}

func ellipsizeText(value string, maxRunes int) string {
	value = singleLineText(value)
	runes := []rune(value)
	if maxRunes <= 0 {
		return ""
	}
	if len(runes) <= maxRunes {
		return value
	}
	if maxRunes == 1 {
		return "…"
	}
	return string(runes[:maxRunes-1]) + "…"
}

func tailText(value string, maxRunes int) string {
	runes := []rune(value)
	if maxRunes <= 0 {
		return ""
	}
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[len(runes)-maxRunes:])
}

func wrapParagraph(value string, maxRunes int) []string {
	if maxRunes <= 0 {
		return []string{""}
	}
	if value == "" {
		return []string{""}
	}

	remaining := []rune(value)
	lines := make([]string, 0, (len(remaining)+maxRunes-1)/maxRunes)
	for len(remaining) > maxRunes {
		cut := maxRunes
		for i := maxRunes; i > 0; i-- {
			if unicode.IsSpace(remaining[i-1]) {
				cut = i - 1
				break
			}
		}
		// A word longer than the available width is split by runes.
		if cut <= 0 {
			cut = maxRunes
		}

		line := strings.TrimRightFunc(string(remaining[:cut]), unicode.IsSpace)
		lines = append(lines, line)
		remaining = remaining[cut:]
		for len(remaining) > 0 && unicode.IsSpace(remaining[0]) {
			remaining = remaining[1:]
		}
	}
	lines = append(lines, string(remaining))
	return lines
}

func wrapText(value string, maxRunes int) []string {
	paragraphs := naturalTextLines(value)
	lines := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		lines = append(lines, wrapParagraph(paragraph, maxRunes)...)
	}
	return lines
}

func limitTextLines(lines []string, maxLines, maxRunes int) []string {
	if maxLines <= 0 || len(lines) <= maxLines {
		return lines
	}
	limited := append([]string(nil), lines[:maxLines]...)
	limited[len(limited)-1] = ellipsizeText(limited[len(limited)-1]+"…", maxRunes)
	return limited
}

func textLinesSize(lines []string, glyphWidth, lineHeight int) Size {
	var size Size
	for _, line := range lines {
		size.W = max(size.W, textLineWidth(line, glyphWidth))
	}
	if len(lines) > 0 {
		size.H = len(lines) * lineHeight
	}
	return size
}

func labelLines(value string, overflow TextOverflow, width, glyphWidth int, maxLines int) []string {
	capacity := textRuneCapacity(width, glyphWidth)
	var lines []string
	switch overflow {
	case TextOverflowWrap:
		lines = wrapText(value, capacity)
	case TextOverflowEllipsis:
		lines = []string{ellipsizeText(value, capacity)}
	default:
		lines = naturalTextLines(value)
	}
	return limitTextLines(lines, maxLines, capacity)
}

func appendClippedText(u *UI, text string, pos Point, clip Rect, clr color.RGBA) int {
	if clip.W <= 0 || clip.H <= 0 {
		return -1
	}
	return u.append(Command{Kind: CommandText, Rect: clip, Pos: pos, Color: clr, Text: text})
}
