package main

import "testing"

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	//zero size check
	if nums := generateRandomElements(0); nums != nil {
		t.Errorf("Expected nil, got %v", nums)
	}

	//small size check
	nums := generateRandomElements(5)
	if len(nums) != 5 {
		t.Errorf("Expected length 5, got %d", len(nums))
	}

	//normal size check
	nums = generateRandomElements(1000)
	if len(nums) != 1000 {
		t.Errorf("Expected length 1000, got %d", len(nums))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"Empty slice", []int{}, 0},
		{"One element", []int{42}, 42},
		{"All equal", []int{5, 5, 5}, 5},
		{"Negative numbers", []int{-5, -1, -10}, -1},
		{"Normal case", []int{1, 5, 6, 8}, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d; want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"Empty slice", []int{}, 0},
		{"One element", []int{42}, 42},
		{"Less then CHUNKS", []int{34, 2, 4, 10, 5}, 34},
		{"Exactly CHUNKS elements", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"More than CHUNKS elements", []int{10, 2, 8, 7, 6, 5, 9, 1, 3, 4}, 10},
		{"All equal elements", []int{5, 5, 5, 5, 5, 5, 5, 5, 5, 5}, 5},
		{"Negative numbers", []int{-1, -5, -3, -10, -2, -8, -7, -6}, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d; want %d", tt.data, got, tt.want)
			}
		})
	}
}
