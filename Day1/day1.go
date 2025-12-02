package main

import (
	"fmt"
	"math"
	"strconv"

	"bufio"
	"log"
	"os"
)

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	// Start at position 50
	safePosition := float64(50)

	numberOfZeros := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// Process the line
		direction := line[0]
		distance, err := strconv.Atoi(line[len(line)-(len(line)-1):])
		if err != nil {
			log.Fatal(err)
		}

		if direction == 'L' {
			safePosition -= float64(distance)
		} else {
			safePosition += float64(distance)
		}

		// wrap around a circular path
		if safePosition < 0 {
			safePosition += 100
		}

		safePosition := math.Mod(safePosition, 100)
		if safePosition == 0 {
			numberOfZeros++
		}
	}

	fmt.Println(numberOfZeros)

}
