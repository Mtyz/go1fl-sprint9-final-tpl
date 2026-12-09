package main

import (
	"testing"
)

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Пустой слайс", []int{}, 0},
		{"Слайс с одним элементом", []int{5}, 5},
		{"Положительные числа", []int{1, 10, 5, 20, 3}, 20},
		{"Отрицательные числа", []int{-5, -10, -2, -8}, -2},
		{"Смешанные числа", []int{-1, 0, 1, -10, 5}, 5},
		{"Все одинаковые", []int{7, 7, 7, 7}, 7},
		{"Большие числа", []int{200_000_000, 300_000_000, 100_000_000}, 300_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			if result != tt.expected {
				t.Errorf("max(%v) = %d; ожидалось %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGenerateRandomElements(t *testing.T) {
	size := 100
	result := generateRandomElements(size)

	if len(result) != size {
		t.Errorf("Ожидали длину %d, получили %d", size, len(result))
	}

}

func TestMaxChunks(t *testing.T) {
	// Проверяем, что maxChunks дает тот же результат, что и maximum
	data := []int{1, 5, 2, 9, 3, 8, 4, 7, 6, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}

	expected := maximum(data)
	result := maxChunks(data)

	if result != expected {
		t.Errorf("maxChunks дало %d, ожидалось %d", result, expected)
	}
}
