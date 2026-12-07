package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-5, 0, 1, 10, 100} {
		data := generateRandomElements(size)
		expectedLength := size
		if expectedLength < 0 {
			expectedLength = 0
		}

		if len(data) != expectedLength {
			t.Errorf("size = %d: получили %d элементов, ожидали %d", size, len(data), expectedLength)
		}
		for _, value := range data {
			if value <= 0 {
				t.Errorf("size = %d: число %d не положительное", size, value)
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"пустой слайс", []int{}, 0},
		{"nil слайс", nil, 0},
		{"один элемент", []int{7}, 7},
		{"максимум в начале", []int{10, 5, 3, 2}, 10},
		{"максимум в конце", []int{1, 4, 6, 12}, 12},
		{"одинаковые числа", []int{5, 5, 5}, 5},
		{"отрицательные числа", []int{-8, -2, -10}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum() = %d, ожидали %d", got, tt.want)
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
		{"пустой слайс", nil, 0},
		{"один элемент", []int{9}, 9},
		{"меньше восьми элементов", []int{3, 10, 2}, 10},
		{"восемь элементов", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"остаток при делении", []int{1, 2, 3, 4, 5, 6, 7, 8, 100}, 100},
		{"максимум в середине", []int{1, 2, 3, 4, 50, 6, 7, 8, 9, 10, 11}, 50},
		{"отрицательные числа", []int{-10, -9, -8, -7, -6, -5, -4, -3, -2}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks() = %d, ожидали %d", got, tt.want)
			}
		})
	}
}
