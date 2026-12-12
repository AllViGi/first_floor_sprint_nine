package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	slcOfSize := []int{1, 5, 10, 15, 20}
	slcOfUncorrectSize := []int{0, -5, -10}
	for _, v := range slcOfSize {
		slc := generateRandomElements(v)
		assert.Equal(t, v, len(slc))

	}
	for _, v := range slcOfUncorrectSize {
		slc := generateRandomElements(v)
		assert.Empty(t, slc)
	}
}

func TestMaximum(t *testing.T) {
	maxNumber := 10000
	slces := [][]int{
		{maxNumber, 3, 4, 54, 1},
		{4, 5, 2, maxNumber, 4, 2},
		{3, 4, 5, 1, maxNumber},
		{maxNumber},
		{maxNumber, maxNumber, maxNumber},
	}
	for _, v := range slces {
		assert.Equal(t, maxNumber, maximum(v))
	}
	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, 0, maximum(nil))
	assert.Equal(t, -1, maximum([]int{-5, -10, -1}))
}
