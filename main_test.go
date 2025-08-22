package main

import (
	"testing"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	result := generateRandomElements(-1)
	if len(result) != 0 {
		t.Errorf("generateRandomElements(-1) = %v; want empty slice", result)
	}

	result = generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("generateRandomElements(0) = %v; want empty slice", result)
	}

	size := 1000
	result = generateRandomElements(size)
	if len(result) != size {
		t.Errorf("generateRandomElements(%d) length = %d; want %d", size, len(result), size)
	}
	for _, v := range result {
		if v < 1 || v > 1_000_000 {
			t.Errorf("generateRandomElements(%d) contains value out of range: %d", size, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{1, 2, 3, 4, 5}, 5},
		{[]int{5, 4, 3, 2, 1}, 5},
		{[]int{-10, -20, -3}, -3},
	}

	for _, tt := range tests {
		got := maximum(tt.data)
		if got != tt.want {
			t.Errorf("maximum(%v) = %d; want %d", tt.data, got, tt.want)
		}
	}

}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},
		{[]int{7}, 7},
		{[]int{1, 3, 2, 8, 5}, 8},
	}

	for _, tt := range tests {
		got := maxChunks(tt.data)
		if got != tt.want {
			t.Errorf("maxChunks(%v) = %d; want %d", tt.data, got, tt.want)
		}
	}

	largeData := make([]int, CHUNKS*1000)
	for i := range largeData {
		largeData[i] = i + 1
	}
	wantMax := CHUNKS * 1000

	gotMax := maxChunks(largeData)
	if gotMax != wantMax {
		t.Errorf("maxChunks(largeData) = %d; want %d", gotMax, wantMax)
	}
}
