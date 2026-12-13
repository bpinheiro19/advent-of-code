package day2

import (
	"testing"
)

func TestDay2Part1Example(t *testing.T) {
	result := day2Part1("test_input.txt")
	expectedResult := 23
	if result != expectedResult {
		t.Errorf("Result was incorrect, got: %d, wanted: %d.", result, expectedResult)
	}
}

func TestDay2Part2Example(t *testing.T) {
	result := day2Part2("test_input.txt")
	expectedResult := 103
	if result != expectedResult {
		t.Errorf("Result was incorrect, got: %d, wanted: %d.", result, expectedResult)
	}
}

func TestDay2Part1(t *testing.T) {
	result := day2Part1("input.txt")
	expectedResult := 3798
	if result != expectedResult {
		t.Errorf("Result was incorrect, got: %d, wanted: %d.", result, expectedResult)
	}
}

func TestDay2Part2(t *testing.T) {
	result := day2Part2("input.txt")
	expectedResult := 6313
	if result != expectedResult {
		t.Errorf("Result was incorrect, got: %d, wanted: %d.", result, expectedResult)
	}
}
