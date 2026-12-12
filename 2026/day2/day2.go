package day2

import (
	"fmt"

	"github.com/bpinheiro19/advent-of-code/utils"
)

func createDistanceMap() map[string]int {
	distanceMap := make(map[string]int)

	waypoints := []string{
		"r",
		"o",
		"y",
		"g",
		"b",
		"v",
	}

	for i := range 6 {
		count := 1

		for j := range 6 {

			if i == j {
				distanceMap[waypoints[i]+waypoints[j]] = 6
				count = 1
			} else if i > j {
				distanceMap[waypoints[i]+waypoints[j]] = 6 - (i - j)

			} else {
				distanceMap[waypoints[i]+waypoints[j]] = count
				count++
			}
		}
	}
	return distanceMap
}

func day2Part1(filename string) int {
	result := 0

	distanceMap := createDistanceMap()

	bList := utils.GetByteListFromFile(filename)

	current := byte('r')

	for _, b := range bList {
		result += distanceMap[string([]byte{current, b})]
		current = b
	}

	return result
}

func day2Part2(filename string) int {
	result := 0
	return result
}

func Run(filename string) {
	fmt.Println("Day2 Part1 Result:", day2Part1(filename))
	fmt.Println("Day2 Part2 Result:", day2Part2(filename))
}
