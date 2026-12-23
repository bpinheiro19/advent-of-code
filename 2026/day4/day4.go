package day4

import (
	"fmt"
	"strings"

	"github.com/bpinheiro19/advent-of-code/utils"
)

func findShortestPattern(s string) int {
	length := len(s)

	for n := 1; n <= length; n++ {
		pattern := make([]byte, n)

		for i := range length {
			index := i % n

			if s[i] != '?' {
				if pattern[index] == 0 {
					pattern[index] = s[i]

				} else if pattern[index] != s[i] {
					break
				}
			}

			if i == length-1 {
				return n
			}
		}

	}
	return length
}

func day4Part1(filename string) int {
	result := 0

	strList := utils.GetStringListFromFile(filename)

	for _, barcode := range strList {
		result += findShortestPattern(barcode)
	}

	return result
}

func day4Part2(filename string) int {
	result := 0

	barcode := strings.Join(utils.GetStringListFromFile(filename), "")
	result += findShortestPattern(barcode)

	return result
}

func Run(filename string) {
	fmt.Println("Day4 Part1 Result:", day4Part1(filename))
	fmt.Println("Day4 Part2 Result:", day4Part2(filename))
}
