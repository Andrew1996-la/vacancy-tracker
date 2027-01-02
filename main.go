package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	jobOpenings := []Vacancy{}

L:
	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		text := scanner.Text()

		parts := strings.Fields(text)
		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "add":
			if len(parts) != 4 {
				fmt.Println("Usage: add <company> <grade> <salary>")
				continue
			}
			salary, err := strconv.Atoi(parts[3])
			if err != nil {
				printErrors("Salary must be an integer:", err)
				continue
			}

			vacancy, err := NewVacancy(parts[1], parts[2], salary)
			if err != nil {
				printErrors("Failed to add vacancy:", err)
				continue
			}

			jobOpenings = append(jobOpenings, vacancy)

			fmt.Println("Vacancy added successfully")

		case "list":
			printVacancies(jobOpenings)
		case "top":
			if len(parts) != 2 {
				fmt.Println("Usage: top <N>")
				continue
			}

			top, err := strconv.Atoi(parts[1])
			if err != nil {
				printErrors("N must be an integer:", err)
				continue
			}

			result, err := topVacancies(jobOpenings, top)
			if err != nil {
				printErrors("Failed to get top vacancies:", err)
				continue
			}

			printVacancies(result)

		case "exit":
			break L
		default:
			fmt.Println("unknown command")
		}

	}

	if err := scanner.Err(); err != nil {
		printErrors("Input error:", err)
	}

	fmt.Println("done")
}
