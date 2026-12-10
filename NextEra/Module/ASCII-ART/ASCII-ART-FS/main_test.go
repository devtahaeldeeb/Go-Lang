package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

const glyphHeight = 8

// createTestBanner creates a predictable in-memory banner
// used only for unit testing.
//
// Known glyph starting indexes:
// space (ASCII 32) -> 1
// A     (ASCII 65) -> 298
// B     (ASCII 66) -> 307
func createTestBanner() []string {
	lines := make([]string, 400)

	const (
		spaceStart = 1
		aStart     = 298
		bStart     = 307
	)

	for row := 0; row < glyphHeight; row++ {
		lines[spaceStart+row] = " "
		lines[aStart+row] = fmt.Sprintf("A%d", row)
		lines[bStart+row] = fmt.Sprintf("B%d", row)
	}

	return lines
}

func TestGetGlyph(t *testing.T) {
	lines := createTestBanner()

	glyph := getGlyph('A', lines)

	if len(glyph) != glyphHeight {
		t.Fatalf(
			"expected %d rows, got %d",
			glyphHeight,
			len(glyph),
		)
	}

	for row := 0; row < glyphHeight; row++ {
		expected := fmt.Sprintf("A%d", row)

		if glyph[row] != expected {
			t.Errorf(
				"row %d: expected %q, got %q",
				row,
				expected,
				glyph[row],
			)
		}
	}
}

func TestRenderSingleCharacter(t *testing.T) {
	lines := createTestBanner()

	result := renderText("A", lines)

	var expected strings.Builder

	for row := 0; row < glyphHeight; row++ {
		fmt.Fprintf(&expected, "A%d\n", row)
	}

	if result != expected.String() {
		t.Errorf(
			"unexpected result\nexpected:\n%q\ngot:\n%q",
			expected.String(),
			result,
		)
	}
}

func TestRenderMultipleCharacters(t *testing.T) {
	lines := createTestBanner()

	result := renderText("AB", lines)

	var expected strings.Builder

	for row := 0; row < glyphHeight; row++ {
		fmt.Fprintf(&expected, "A%dB%d\n", row, row)
	}

	if result != expected.String() {
		t.Errorf(
			"unexpected result\nexpected:\n%q\ngot:\n%q",
			expected.String(),
			result,
		)
	}
}

func TestRenderEmptyString(t *testing.T) {
	lines := createTestBanner()

	result := renderText("", lines)

	if result != "" {
		t.Errorf(
			"expected empty output, got %q",
			result,
		)
	}
}

func TestRenderNewlineOnly(t *testing.T) {
	lines := createTestBanner()

	result := renderText("\\n", lines)

	expected := "\n"

	if result != expected {
		t.Errorf(
			"expected %q, got %q",
			expected,
			result,
		)
	}
}

func TestRenderTextWithNewline(t *testing.T) {
	lines := createTestBanner()

	result := renderText("A\\nB", lines)

	var expected strings.Builder

	for row := 0; row < glyphHeight; row++ {
		fmt.Fprintf(&expected, "A%d\n", row)
	}

	for row := 0; row < glyphHeight; row++ {
		fmt.Fprintf(&expected, "B%d\n", row)
	}

	if result != expected.String() {
		t.Errorf(
			"unexpected multiline result\nexpected:\n%q\ngot:\n%q",
			expected.String(),
			result,
		)
	}
}

func TestRenderDoubleNewline(t *testing.T) {
	lines := createTestBanner()

	result := renderText("A\\n\\nB", lines)

	var expected strings.Builder

	for row := 0; row < glyphHeight; row++ {
		fmt.Fprintf(&expected, "A%d\n", row)
	}

	expected.WriteString("\n")

	for row := 0; row < glyphHeight; row++ {
		fmt.Fprintf(&expected, "B%d\n", row)
	}

	if result != expected.String() {
		t.Errorf(
			"unexpected double-newline result\nexpected:\n%q\ngot:\n%q",
			expected.String(),
			result,
		)
	}
}

func TestRenderSpace(t *testing.T) {
	lines := createTestBanner()

	result := renderText(" ", lines)

	expected := strings.Repeat(" \n", glyphHeight)

	if result != expected {
		t.Errorf(
			"unexpected space rendering\nexpected:\n%q\ngot:\n%q",
			expected,
			result,
		)
	}
}

func TestBannerFiles(t *testing.T) {
	bannerFiles := []string{
		"standard.txt",
		"shadow.txt",
		"thinkertoy.txt",
	}

	for _, bannerFile := range bannerFiles {
		t.Run(bannerFile, func(t *testing.T) {
			data, err := os.ReadFile(bannerFile)
			if err != nil {
				t.Fatalf(
					"could not read %s: %v",
					bannerFile,
					err,
				)
			}

			text := string(data)
			text = strings.ReplaceAll(text, "\r\n", "\n")

			lines := strings.Split(text, "\n")

			if len(lines) < 855 {
				t.Fatalf(
					"%s appears incomplete: expected at least 855 lines, got %d",
					bannerFile,
					len(lines),
				)
			}

			glyph := getGlyph('A', lines)

			if len(glyph) != glyphHeight {
				t.Fatalf(
					"expected A glyph in %s to contain %d rows, got %d",
					bannerFile,
					glyphHeight,
					len(glyph),
				)
			}

			result := renderText("A", lines)
			if result == "" {
				t.Fatalf(
					"expected %s to render A, got empty output",
					bannerFile,
				)
			}
		})
	}
}
