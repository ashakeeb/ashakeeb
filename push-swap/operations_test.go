package main

import (
	"fmt"
	"reflect"
	"testing"
	"push-swap/operations"
)

func TestSa(t *testing.T) {
	stackA := []int{4, 7, 2, 9}

	operations.Sa(stackA)

	expected := []int{7, 4, 2, 9}

	if !reflect.DeepEqual(stackA, expected) {
		t.Errorf("expected %v, got %v", expected, stackA)
	}
}

func TestSb(t *testing.T) {
	stackB := []int{6, 3, 8}

	operations.Sb(stackB)

	expected := []int{3, 6, 8}

	if !reflect.DeepEqual(stackB, expected) {
		t.Errorf("expected %v, got %v", expected, stackB)
	}
}
func TestSs(t *testing.T) {
	stackA := []int{5, 2, 9}
	stackB := []int{8, 4, 1}

	operations.Ss(stackA, stackB)

	expectedA := []int{2, 5, 9}
	expectedB := []int{4, 8, 1}

	if !reflect.DeepEqual(stackA, expectedA) {
		t.Errorf("A: expected %v, got %v", expectedA, stackA)
	}

	if !reflect.DeepEqual(stackB, expectedB) {
		t.Errorf("B: expected %v, got %v", expectedB, stackB)
	}
}
func TestPa(t *testing.T) {
	stackA := []int{4, 7}
	stackB := []int{2, 9}

	operations.Pa(&stackA, &stackB)

	expectedA := []int{2, 4, 7}
	expectedB := []int{9}

	if !reflect.DeepEqual(stackA, expectedA) {
		t.Errorf("A: expected %v, got %v", expectedA, stackA)
	}

	if !reflect.DeepEqual(stackB, expectedB) {
		t.Errorf("B: expected %v, got %v", expectedB, stackB)
	}
}
func TestPb(t *testing.T) {
	stackA := []int{4, 7}
	stackB := []int{2, 9}

	operations.Pb(&stackA, &stackB)

	expectedA := []int{7}
	expectedB := []int{4, 2, 9}

	if !reflect.DeepEqual(stackA, expectedA) {
		t.Errorf("A: expected %v, got %v", expectedA, stackA)
	}

	if !reflect.DeepEqual(stackB, expectedB) {
		t.Errorf("B: expected %v, got %v", expectedB, stackB)
	}
}
func TestRa(t *testing.T) {
	stackA := []int{3, 8, 2, 5}

	operations.Ra(&stackA)

	expected := []int{8, 2, 5, 3}

	if !reflect.DeepEqual(stackA, expected) {
		t.Errorf("expected %v, got %v", expected, stackA)
	}
}
func TestRb(t *testing.T) {
	stackB := []int{6, 3, 8, 1}

	operations.Rb(&stackB)

	expected := []int{3, 8, 1, 6}

	if !reflect.DeepEqual(stackB, expected) {
		t.Errorf("expected %v, got %v", expected, stackB)
	}
}
func TestSortThree(t *testing.T) {
	tests := []struct {
		input    []int
		expected []int
	}{
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{1, 3, 2}, []int{1, 2, 3}},
		{[]int{2, 1, 3}, []int{1, 2, 3}},
		{[]int{2, 3, 1}, []int{1, 2, 3}},
		{[]int{3, 1, 2}, []int{1, 2, 3}},
		{[]int{3, 2, 1}, []int{1, 2, 3}},
	}

	for _, test := range tests {
		t.Run(fmt.Sprint(test.input), func(t *testing.T) {
			stackA := append([]int{}, test.input...)

			sortThree(&stackA)

			if !reflect.DeepEqual(stackA, test.expected) {
				t.Errorf("expected %v, got %v", test.expected, stackA)
			}
		})
	}
}
func TestFindSmallest(t *testing.T) {
	numbers := []int{4, 2, 3, 1}

	got := findSmallest(numbers)

	if got != 3 {
		t.Errorf("expected index 3, got %d", got)
	}
}
func TestMoveSmallestToTop(t *testing.T) {
	stackA := []int{4, 2, 3, 1}

	instructions := moveSmallestToTop(&stackA)

	expected := []int{1, 4, 2, 3}

	if !reflect.DeepEqual(stackA, expected) {
		t.Errorf("expected %v, got %v", expected, stackA)
	}

	if !reflect.DeepEqual(instructions, []string{"rra"}) {
		t.Errorf("expected [Rra], got %v", instructions)
	}
}
func TestSortFour(t *testing.T) {
	stackA := []int{4, 2, 3, 1}
	stackB := []int{}

	instructions := sortFour(&stackA, &stackB)

	expected := []int{1, 2, 3, 4}

	if !reflect.DeepEqual(stackA, expected) {
		t.Errorf("expected Stack A %v, got %v", expected, stackA)
	}

	if len(stackB) != 0 {
		t.Errorf("expected Stack B to be empty, got %v", stackB)
	}

	if len(instructions) == 0 {
		t.Error("expected sorting instructions, got none")
	}
}
func TestSortFive(t *testing.T) {
	stackA := []int{5, 3, 4, 1, 2}
	stackB := []int{}

	instructions := sortFive(&stackA, &stackB)

	expectedA := []int{1, 2, 3, 4, 5}
	expectedB := []int{}

	if !reflect.DeepEqual(stackA, expectedA) {
		t.Errorf("expected Stack A %v, got %v", expectedA, stackA)
	}

	if !reflect.DeepEqual(stackB, expectedB) {
		t.Errorf("expected Stack B %v, got %v", expectedB, stackB)
	}

	if len(instructions) == 0 {
		t.Error("expected instructions, got none")
	}
}
func TestIndexNumbers(t *testing.T) {
	numbers := []int{50, -10, 30, 20}

	result := indexNumbers(numbers)

	expected := []int{3, 0, 2, 1}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}
func TestGetBit(t *testing.T) {
	if getBit(2, 0) != 0 {
		t.Error("expected 0")
	}

	if getBit(2, 1) != 1 {
		t.Error("expected 1")
	}
}

func TestRadixSort(t *testing.T) {
	stackA := []int{500000, -20, 1000000, 50}
	var stackB []int

	radixSort(&stackA, &stackB)

	expected := []int{-20, 50, 500000, 1000000}

	if !reflect.DeepEqual(stackA, expected) {
		t.Errorf("Expected %v, got %v", expected, stackA)
	}

	if len(stackB) != 0 {
		t.Errorf("Stack B should be empty, got %v", stackB)
	}
}
