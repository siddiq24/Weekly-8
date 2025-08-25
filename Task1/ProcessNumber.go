package task1

import (
	"errors"
	"fmt"
)

func ProcessNumber(nums []int) ([]int, error) {
	fmt.Println("\nInput : ", nums)
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Terjadi Error :", r)
		}
	}()
	var result []int

	if nums == nil {
		return result, errors.New("no data provide")
	}

	if len(nums) == 0 {
		panic("empty list provide")
	}
	for _, num := range nums {
		result = append(result, num*2)
	}
	return result, nil
}
