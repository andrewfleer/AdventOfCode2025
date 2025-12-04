package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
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
		currentMax := 0

		for i := 0; i < len(line)-1; i++ {
			for j := i + 1; j < len(line); j++ {
				voltage, err := strconv.Atoi(string(line[i]) + string(line[j]))
				if err != nil {
					log.Fatal(err)
				}

				if voltage > currentMax {
					currentMax = voltage
				}
			}
		}

		totalVoltage += currentMax
	}

	fmt.Println(totalVoltage)
}
