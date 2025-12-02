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
	safePosition := 50

	numberOfZeros := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		newPosition := 0
		line := scanner.Text()
		// Process the line
		direction := line[0]
		distance, err := strconv.Atoi(line[len(line)-(len(line)-1):])
		if err != nil {
			log.Fatal(err)
		}

		if direction == 'L' {
			newPosition = safePosition - distance
		} else {
			newPosition = safePosition + distance
		}

		numberOfFullRotations := math.Floor(float64(distance) / float64(100))
		numberOfZeros += int(numberOfFullRotations)

		newPosition = mod(newPosition, 100)

		if direction == 'L' && newPosition != 0 && safePosition != 0 && newPosition > safePosition {
			numberOfZeros++
		} else if direction == 'R' && newPosition != 0 && safePosition != 0 && newPosition < safePosition {
			numberOfZeros++
		}

		if newPosition == 0 {
			numberOfZeros++
		}

		fmt.Printf("Line: %v, SafePosition: %v, NewPosition: %v, NumberOfZeros: %d\n", line, safePosition, newPosition, numberOfZeros)

		safePosition = newPosition
	}

	fmt.Println(numberOfZeros)

}

func mod(a, b int) int {
	return (a%b + b) % b
}
