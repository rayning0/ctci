package main

import (
	"testing"

	"slices"
)

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)
	for i, n := range nums {
		diff := target - n
		if idx, ok := seen[diff]; ok {
			return []int{idx, i}
		} else {
			seen[n] = i
		}
	}
	return nil
}

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
	}
	for _, tt := range tests {
		got := twoSum(tt.nums, tt.target)
		if !slices.Equal(got, tt.want) {
			t.Errorf("got: %v, want: %v", got, tt.want)
		}
	}
}
