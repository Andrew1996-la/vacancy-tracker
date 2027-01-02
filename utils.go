package main

import (
	"fmt"
	"strings"
)

func printVacancies(listVacancy []Vacancy) {
	for _, vacancy := range listVacancy {
		fmt.Printf("company: %s\ngrade: %s\nsalary: %d\n", vacancy.Company, vacancy.Grade, vacancy.Salary)
		fmt.Println("----------")
	}
}

func printErrors(title string, err error) {
	if err == nil {
		return
	}
	
	fmt.Println(title)

	for _, message := range strings.Split(err.Error(), "\n") {
		fmt.Println(" -", message)
	}
}
