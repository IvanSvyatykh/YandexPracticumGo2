package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -10},
		{name: "one element", size: 1},
		{name: "several elements", size: 100},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := generateRandomElements(test.size)

			if data == nil {
				t.Fatalf("generateRandomElements(%d) returned nil, want non-nil slice", test.size)
			}

			expectedLen := test.size
			if expectedLen < 0 {
				expectedLen = 0
			}

			if len(data) != expectedLen {
				t.Fatalf("generateRandomElements(%d) returned slice of length %d, want %d",
					test.size, len(data), expectedLen)
			}

			for i, value := range data {
				if value <= 0 {
					t.Fatalf("element %d is %d, want a positive number", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{42}, want: 42},
		{name: "maximum at the beginning", data: []int{9, 3, 1, 4, 5}, want: 9},
		{name: "maximum in the middle", data: []int{3, 1, 9, 4, 5}, want: 9},
		{name: "maximum at the end", data: []int{3, 1, 4, 5, 9}, want: 9},
		{name: "all elements equal", data: []int{7, 7, 7}, want: 7},
		{name: "negative numbers", data: []int{-5, -2, -9}, want: -2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maximum(test.data)
			if got != test.want {
				t.Fatalf("maximum(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	dataWithMaximumInRemainder := make([]int, 17)
	for i := range dataWithMaximumInRemainder {
		dataWithMaximumInRemainder[i] = i
	}
	dataWithMaximumInRemainder[len(dataWithMaximumInRemainder)-1] = 100

	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil slice", data: nil, want: 0},
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{42}, want: 42},
		{name: "fewer elements than chunks", data: []int{3, 8, 1}, want: 8},
		{name: "exactly chunks elements", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "maximum in the remainder", data: dataWithMaximumInRemainder, want: 100},
		{name: "negative numbers", data: []int{-5, -2, -9, -1, -7, -3, -4, -6}, want: -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maxChunks(test.data)
			if got != test.want {
				t.Fatalf("maxChunks(%v) = %d, want %d", test.data, got, test.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	data := generateRandomElements(10_000)

	want := maximum(data)
	got := maxChunks(data)

	if got != want {
		t.Fatalf("maxChunks() = %d, want %d (maximum())", got, want)
	}
}
