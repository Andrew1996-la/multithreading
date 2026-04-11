package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"size 0", 0},
		{"size 1", 1},
		{"negative size", -10},
		{"small size", 100},
		{"big size", 100_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if tt.size <= 0 {
				assert.Empty(t, result)
				return
			}

			assert.Len(t, result, tt.size)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"base slice", []int{1, 2, 3, 4, 5}, 5},
		{"all equal", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name  string
		input []int
	}{
		{"empty slice", []int{}},
		{"one element", []int{5}},
		{"base slice", []int{1, 2, 3, 4, 5}},
		{"all equal", []int{7, 7, 7, 7}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expected := maximum(tt.input)
			result := maxChunks(tt.input)

			assert.Equal(t, expected, result)
		})
	}
}
