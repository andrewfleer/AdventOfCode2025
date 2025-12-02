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

	invalidSum := 0
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// Process the line
		productIds := strings.Split(line, ",")
		for _, productRange := range productIds {
			//fmt.Println("Processing range:", productRange)
			rangeParts := strings.Split(productRange, "-")
			min, err := strconv.Atoi(rangeParts[0])
			if err != nil {
				log.Fatal(err)
			}
			max, err := strconv.Atoi(rangeParts[1])
			if err != nil {
				log.Fatal(err)
			}
			for i := min; i <= max; i++ {
				id := strconv.Itoa(i)
				if len(id)%2 != 0 {
					continue
				}

				if isRepeat(id) {
					invalidSum += i
				}

			}
		}

		fmt.Println(invalidSum)
	}
}

func isRepeat(id string) bool {
	length := len(id)
	half := length / 2
	leftSide := id[:half]
	rightSide := id[half:]

	return leftSide == rightSide
}
