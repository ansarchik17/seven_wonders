package main

import (
	"fmt"
	"math"
)

func main() {
	result := SevenWondersScience(2, 1, 1)
	fmt.Println(result)
}
func SevenWondersScience(compasses int, gears int, tablets int) int {
	setCount := min(compasses, gears, tablets)
	setPoints := 7 * setCount
	squarePoints := math.Pow(float64(compasses), 2) + math.Pow(float64(gears), 2) + math.Pow(float64(tablets), 2)
	totalPoints := setPoints + int(squarePoints)
	return totalPoints
}
