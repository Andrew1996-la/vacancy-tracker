package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Vacancy struct {
	Company string
	Grade   string
	Salary  int
}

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
				fmt.Println("salary must be integer")
				continue
			}

			jobOpenings = append(jobOpenings, Vacancy{
				Company: parts[1],
				Grade:   parts[2],
				Salary:  salary,
			})

			fmt.Println("Vacancy added successfully")

		case "list":
			for _, vacancy := range jobOpenings {
				fmt.Printf("company: %s\ngrade: %s\nsalary: %d\n", vacancy.Company, vacancy.Grade, vacancy.Salary)
				fmt.Println("----------")
			}
		case "top":
			if len(parts) != 2 {
				fmt.Println("Usage: top <N>")
				continue
			}

			top, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("top must be integer")
				continue
			}

			if top <= 0 {
				fmt.Println("top must be more than 0")
				continue
			}

			if top > len(jobOpenings) {
				top = len(jobOpenings)
			}

			topList := slices.Clone(jobOpenings)

			sort.Slice(topList, func(i, j int) bool {
				return topList[i].Salary > topList[j].Salary
			})

			result := topList[:top]

			for _, vacancy := range result {
				fmt.Printf("company: %s\ngrade: %s\nsalary: %d\n", vacancy.Company, vacancy.Grade, vacancy.Salary)
				fmt.Println("----------")
			}

		case "exit":
			break L
		default:
			fmt.Println("unknown command")
		}

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("input error", err)
	}

	fmt.Println("done")
}
