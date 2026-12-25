package day5

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/bpinheiro19/advent-of-code/utils"
)

type Microwave struct {
	value   string
	buttons []string
}

func (microwave *Microwave) resetMicrowaveValue() {
	microwave.value = "0"
}

func (microwave *Microwave) updateMicrowaveValue(value int, base int) {
	microwave.value = strconv.FormatInt(int64(value), base)
}

func (microwave *Microwave) extractButtons(filename string) {
	str := strings.Join(utils.GetStringListFromFile(filename), "")

	pattern := regexp.MustCompile(`\[([^\]]*)\]`)
	matches := pattern.FindAllStringSubmatch(str, -1)

	var result []string
	for _, s := range matches {
		result = append(result, s[1])
	}
	microwave.buttons = result
}

func (microwave *Microwave) appends(a string) {
	if microwave.value == "0" {
		microwave.value = a
	} else {
		microwave.value += a
	}
}

func (microwave *Microwave) mult(a string) {
	microwave.updateMicrowaveValue(utils.StringToInt(a)*utils.StringToInt(microwave.value), 10)
}

func (microwave *Microwave) div(a string) {
	microwave.updateMicrowaveValue(utils.StringToInt(microwave.value)/utils.StringToInt(a), 10)
}

func (microwave *Microwave) replace(a string, b string) {
	microwave.value = strings.ReplaceAll(microwave.value, a, b)
}

func (microwave *Microwave) octal() {
	microwave.updateMicrowaveValue(utils.StringToInt(microwave.value), 8)
}

func (microwave *Microwave) bksp() {
	microwave.updateMicrowaveValue(utils.StringToInt(microwave.value)/10, 10)
}

func (microwave *Microwave) executeInstruction(button string) {
	switch {
	case strings.HasPrefix(button, "*"):
		microwave.mult(strings.TrimPrefix(button, "*"))

	case strings.HasPrefix(button, "/"):
		microwave.div(strings.TrimPrefix(button, "/"))

	case strings.Contains(button, "->"):
		parts := strings.Split(button, "->")
		microwave.replace(parts[0], parts[1])

	case button == "oct":
		microwave.octal()

	case button == "bksp":
		microwave.bksp()

	default:
		microwave.appends(button)
	}
}

func (microwave *Microwave) executeAndAdd(numbers map[string]int, buttons ...string) {
	microwave.resetMicrowaveValue()

	for _, button := range buttons {
		microwave.executeInstruction(button)
	}

	if numbers[microwave.value] == 0 {
		numbers[microwave.value] = 1
	}
}

func (microwave *Microwave) findNumbersWith3ButtonPresses() map[string]int {
	numbers := make(map[string]int)

	for _, button1 := range microwave.buttons {
		microwave.executeAndAdd(numbers, button1)

		for _, button2 := range microwave.buttons {
			microwave.executeAndAdd(numbers, button1, button2)

			for _, button3 := range microwave.buttons {
				microwave.executeAndAdd(numbers, button1, button2, button3)
			}
		}
	}
	return numbers
}

func (microwave *Microwave) findNumbersWithNButtonPresses() map[string]int {
	numbers := make(map[string]int)

	queue := []int{0}

	for len(queue) > 0 {

		for _, button := range microwave.buttons {
			microwave.updateMicrowaveValue(queue[0], 10)
			microwave.executeInstruction(button)

			if utils.StringToInt(microwave.value) > 9999 {
				continue
			}

			if numbers[microwave.value] == 0 {
				numbers[microwave.value] = 1
				queue = append(queue, utils.StringToInt(microwave.value))
			}
		}
		queue = queue[1:]
	}
	return numbers
}

func sumNumbers(numbers map[string]int) int {
	result := 0
	for a := range numbers {
		result += utils.StringToInt(a)
	}
	return result
}

func day5Part1(filename string) int {
	microwave := &Microwave{}
	microwave.resetMicrowaveValue()
	microwave.extractButtons(filename)

	numbers := microwave.findNumbersWith3ButtonPresses()

	return sumNumbers(numbers)
}

func day5Part2(filename string) int {
	microwave := &Microwave{}
	microwave.resetMicrowaveValue()
	microwave.extractButtons(filename)

	numbers := microwave.findNumbersWithNButtonPresses()

	return sumNumbers(numbers)
}

func Run(filename string) {
	fmt.Println("Day5 Part1 Result:", day5Part1(filename))
	fmt.Println("Day5 Part2 Result:", day5Part2(filename))
}
