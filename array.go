package main

import (
	"fmt"
	"math/rand"
	"time"
)

func unique2D(rows, cols, start, end int) ([][]int, error) {
	total := rows * cols
	if total > end-start+1 {
		return nil, fmt.Errorf("range too small for unique values")
	}

	rand.Seed(time.Now().UnixNano())

	// создаём пул чисел
	nums := make([]int, 0, end-start+1)
	for i := start; i <= end; i++ {
		nums = append(nums, i)
	}

	// shuffle
	rand.Shuffle(len(nums), func(i, j int) {
		nums[i], nums[j] = nums[j], nums[i]
	})

	// берем нужное количество
	nums = nums[:total]

	// заполняем матрицу
	matrix := make([][]int, rows)
	idx := 0

	for i := 0; i < rows; i++ {
		matrix[i] = make([]int, cols)
		for j := 0; j < cols; j++ {
			matrix[i][j] = nums[idx]
			idx++
		}
	}

	return matrix, nil
}

func main() {
	m, _ := unique2D(3, 4, 1, 100)
	for _, row := range m {
		fmt.Println(row)
	}
}
