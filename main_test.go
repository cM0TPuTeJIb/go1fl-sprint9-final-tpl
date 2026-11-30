package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{name: "нулевой размер", size: 0, expected: 0},
		{name: "отрицательный размер", size: -5, expected: 0},
		{name: "один элемент", size: 1, expected: 1},
		{name: "много элементов", size: 1000, expected: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			if data == nil {
				t.Fatal("функция не должна возвращать nil")
			}
			if len(data) != tt.expected {
				t.Fatalf("ожидалась длина %d, получено %d", tt.expected, len(data))
			}
			for i, value := range data {
				if value <= 0 {
					t.Fatalf("элемент %d должен быть положительным, получено %d", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{name: "nil слайс", data: nil, expected: 0},
		{name: "пустой слайс", data: []int{}, expected: 0},
		{name: "один элемент", data: []int{42}, expected: 42},
		{name: "максимум в начале", data: []int{9, 1, 5}, expected: 9},
		{name: "максимум в середине", data: []int{1, 9, 5}, expected: 9},
		{name: "максимум в конце", data: []int{1, 5, 9}, expected: 9},
		{name: "одинаковые элементы", data: []int{7, 7, 7}, expected: 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.expected {
				t.Errorf("ожидалось %d, получено %d", tt.expected, got)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{name: "nil слайс", data: nil, expected: 0},
		{name: "пустой слайс", data: []int{}, expected: 0},
		{name: "один элемент", data: []int{42}, expected: 42},
		{name: "меньше элементов, чем частей", data: []int{3, 8, 1}, expected: 8},
		{name: "ровно CHUNKS элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, expected: 8},
		// 17 элементов не делятся на 8 нацело: максимум стоит в «хвосте».
		{name: "максимум в остатке", data: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 99}, expected: 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.expected {
				t.Errorf("ожидалось %d, получено %d", tt.expected, got)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	data := generateRandomElements(100_003)
	if got, want := maxChunks(data), maximum(data); got != want {
		t.Errorf("maxChunks вернула %d, maximum вернула %d", got, want)
	}
}
