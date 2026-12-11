package day1

import (
	"fmt"
	"sort"

	"github.com/bpinheiro19/advent-of-code/utils"
)

type Id struct {
	number string
	count  int
}

func createCountMap(strList []string) map[string]int {
	count := make(map[string]int)

	for _, b := range strList {
		count[b] += 1
	}
	return count
}

func createIdList(count map[string]int) []Id {
	ids := make([]Id, 0)
	for k, v := range count {
		ids = append(ids, Id{number: k, count: v})
	}
	return ids
}

func day1Part1(filename string) int {
	result := 0

	strList := utils.GetStringListFromFile(filename)

	count := createCountMap(strList)
	ids := createIdList(count)

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].count > ids[j].count
	})

	result = utils.StringToInt(ids[0].number) * utils.StringToInt(ids[1].number) * utils.StringToInt(ids[2].number)

	return result
}

func day1Part2(filename string) int {
	result := 0
	strList := utils.GetStringListFromFile(filename)

	count := createCountMap(strList)
	ids := createIdList(count)

	sort.Slice(ids, func(i, j int) bool {
		return ids[i].count < ids[j].count
	})

	result = utils.StringToInt(ids[0].number) * utils.StringToInt(ids[1].number) * utils.StringToInt(ids[2].number)

	return result
}

func Run(filename string) {
	fmt.Println("Day1 Part1 Result:", day1Part1(filename))
	fmt.Println("Day1 Part2 Result:", day1Part2(filename))
}
