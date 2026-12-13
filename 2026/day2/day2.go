package day2

import (
	"fmt"
	"sort"

	"github.com/bpinheiro19/advent-of-code/utils"
)

type Robot struct {
	program     []byte
	distanceMap map[string]int
	current     byte
}

func (robot *Robot) init(filename string) {
	robot.program = utils.GetByteListFromFile(filename)
	robot.current = byte('r')
	robot.createDistanceMap()
}

func (robot *Robot) createDistanceMap() {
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
	robot.distanceMap = distanceMap
}

func (robot *Robot) sortProgram() {
	sort.Slice(robot.program, func(i, j int) bool {
		return robot.distanceMap[string([]byte{robot.current, robot.program[i]})] > robot.distanceMap[string([]byte{robot.current, robot.program[j]})]
	})
}

func (robot *Robot) findTotalDistance() int {
	result := 0

	for _, b := range robot.program {
		result += robot.distanceMap[string([]byte{robot.current, b})]
		robot.current = b
	}

	return result
}

func day2Part1(filename string) int {
	robot := &Robot{}
	robot.init(filename)
	return robot.findTotalDistance()
}

func day2Part2(filename string) int {
	robot := &Robot{}
	robot.init(filename)
	robot.sortProgram()
	return robot.findTotalDistance()
}

func Run(filename string) {
	fmt.Println("Day2 Part1 Result:", day2Part1(filename))
	fmt.Println("Day2 Part2 Result:", day2Part2(filename))
}
