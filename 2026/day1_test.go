package main

import (
	"os"
	"testing"
)

func TestPart1(t *testing.T) {
	data, err := os.ReadFile("./inputs/day1_small.txt")
	if err != nil {
		t.Errorf("Failed to open file: %s", err)
	}

	result := Part1(data)
	expected := 186276
	if result != expected {
		t.Errorf("Expected: %d, got: %d", expected, result)
	}
}

func TestPart2(t *testing.T) {
	data, err := os.ReadFile("./inputs/day1_small.txt")
	if err != nil {
		t.Errorf("Failed to open file: %s", err)
	}

	result := Part2(data)
	expected := 193050
	if result != expected {
		t.Errorf("Expected: %d, got: %d", expected, result)
	}
}
