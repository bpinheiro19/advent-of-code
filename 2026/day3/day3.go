package day3

import (
	"fmt"

	"github.com/bpinheiro19/advent-of-code/utils"
)

type Forest struct {
	trees [][]byte
}

func NewForest(filename string) *Forest {
	return &Forest{
		trees: utils.CreateByte2DArray(filename),
	}
}

func (forest *Forest) inBounds(x int, y int) bool {
	return x >= 0 && y >= 0 && x < len(forest.trees) && y < len(forest.trees[x])
}

func (forest *Forest) findAllHorizontalTrees(x int, y int) []int {
	var trees []int
	for j := y + 1; j < len(forest.trees[x]); j++ {
		if forest.trees[x][j] == '#' {
			trees = append(trees, j)
		}
	}
	return trees
}

func (forest *Forest) checkTreeSquare(x int, y int) int {
	count := 0
	for _, w := range forest.findAllHorizontalTrees(x, y) {

		distance := w - y

		if forest.inBounds(x, w) && forest.trees[x][w] == '#' &&
			forest.inBounds(x+distance, w) && forest.trees[x+distance][w] == '#' &&
			forest.inBounds(x+distance, y) && forest.trees[x+distance][y] == '#' {
			count++
			println("Found tree square at:", x, y, " - ", x, w, " - ", x+distance, w, " - ", x+distance, y)
		}
	}
	return count
}

func day3Part1(filename string) int {
	result := 0

	forest := NewForest(filename)

	for i := 0; i < len(forest.trees); i++ {
		for j := 0; j < len(forest.trees[i]); j++ {

			if forest.trees[i][j] == '#' {
				result += forest.checkTreeSquare(i, j)
			}
		}
	}
	return result
}

func day3Part2(filename string) int {
	result := 0
	return result
}

func Run(filename string) {
	fmt.Println("Day3 Part1 Result:", day3Part1(filename))
	fmt.Println("Day3 Part2 Result:", day3Part2(filename))
}
