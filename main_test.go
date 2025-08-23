package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"negative size", -1, 0},
		{"zero size", 0, 0},
		{"positive size", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			assert.Equal(t, tt.wantLen, len(result))
			if tt.size > 0 {
				for _, v := range result {
					assert.GreaterOrEqual(t, v, 0)
				}
			}
		})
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
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("data=%v", tt.data), func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equal(t, tt.want, got)
		})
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
		{makeRange(1, CHUNKS+1), CHUNKS + 1},
		{makeRange(1, CHUNKS+2), CHUNKS + 2},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("len=%d", len(tt.data)), func(t *testing.T) {

			got := maxChunks(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}

func makeRange(min, max int) []int {
	a := make([]int, max-min+1)
	for i := range a {
		a[i] = min + i
	}
	return a
}
