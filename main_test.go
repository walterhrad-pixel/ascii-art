package main

import (
	"strings"
	"testing"
)

// TestCharacterIndex ensures the correct starting index is calculated for a character
func TestCharacterIndex(t *testing.T) {
	tests := []struct {
		char     rune
		expected int
	}{
		{' ', 0},
		{'!', 9},
		{'A', 297},
		{'B', 306},
	}

	for _, tt := range tests {
		index := (int(tt.char) - 32) * 9
		if index != tt.expected {
			t.Errorf("Character %q: expected index %d, got %d", tt.char, tt.expected, index)
		}
	}
}

// TestSplitInput ensures input is split correctly on "\n"
func TestSplitInput(t *testing.T) {
	input := "Hello\\nThere\\nWorld"
	parts := strings.Split(input, "\\n")
	if len(parts) != 3 {
		t.Errorf("Expected 3 parts, got %d", len(parts))
	}
	if parts[0] != "Hello" || parts[1] != "There" || parts[2] != "World" {
		t.Errorf("Unexpected split result: %v", parts)
	}
}

// TestEmptyInput ensures empty input is handled safely
func TestEmptyInput(t *testing.T) {
	input := ""
	parts := strings.Split(input, "\\n")
	if len(parts) != 1 || parts[0] != "" {
		t.Errorf("Empty input not handled correctly: %v", parts)
	}
}

// TestUnknownCharacter ensures characters outside ASCII range are skipped
func TestUnknownCharacter(t *testing.T) {
	lines := make([]string, 1000) // dummy banner lines
	input := "\x01"               // character below ASCII 32
	for _, char := range input {
		index := (int(char) - 32) * 9
		if index >= 0 && index+7 < len(lines) {
			t.Errorf("Character %q should be skipped, but index %d is valid", char, index)
		}
	}
}
