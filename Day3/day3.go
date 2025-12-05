package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	totalVoltage := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		charMap := make(map[int][]int)
		for index, char := range line {
			intVal, err := strconv.Atoi(string(char))
			if err != nil {
				log.Fatal(err)
			}
			charMap[intVal] = append(charMap[intVal], index)
		}

		lineVoltage := findMaxVoltage(line)
		if lineVoltage == -1 {
			fmt.Println("Error calculating line voltage for line:", line)
			break
		}
		totalVoltage += lineVoltage
	}

	fmt.Println(totalVoltage)
}

func findMaxVoltage(line string) int {
	var voltageString strings.Builder
	maxLength := 12
	index := 0
	temp := 0

	for i := maxLength; i >= 1; i-- {
		maxBattery := 0
		for j := index; j <= len(line)-i; j++ {
			currentChar := line[j]
			intVal, err := strconv.Atoi(string(currentChar))
			if err != nil {
				return -1
			}
			if intVal > maxBattery {
				maxBattery = intVal
				temp = j
			}

		}
		voltageString.WriteString(strconv.Itoa(maxBattery))

		index = temp + 1
	}

	voltage, err := strconv.Atoi(string(voltageString.String()))
	fmt.Println("Voltage String:", voltageString.String())
	if err != nil {
		return -1
	}

	return voltage
}
