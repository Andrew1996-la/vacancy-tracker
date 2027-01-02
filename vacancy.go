package main

import (
	"errors"
	"slices"
	"sort"
	"strings"
)

var (
	ErrEmptyValue = errors.New("empty value")
	ErrSalary     = errors.New("salary must be more than 0")
	ErrGrade      = errors.New("valid grades: senior, middle, junior")
)

type Vacancy struct {
	Company string
	Grade   string
	Salary  int
}

type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return e.Field + ": " + e.Err.Error()
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

func NewVacancy(company, grade string, salary int) (Vacancy, error) {
	vacancy := Vacancy{
		Company: company,
		Grade:   grade,
		Salary:  salary,
	}

	if err := vacancy.Validate(); err != nil {
		return Vacancy{}, err
	}

	return vacancy, nil
}

func (v *Vacancy) Validate() error {
	validGrades := []string{"junior", "middle", "senior"}
	var errs []error

	if strings.TrimSpace(v.Company) == "" {
		errs = append(errs, &FieldError{
			Field: "company",
			Err:   ErrEmptyValue,
		})
	}

	if v.Salary <= 0 {
		errs = append(errs, &FieldError{
			Field: "salary",
			Err:   ErrSalary,
		})
	}

	if !slices.Contains(validGrades, v.Grade) {
		errs = append(errs, &FieldError{
			Field: "grades",
			Err:   ErrGrade,
		})
	}

	return errors.Join(errs...)
}

func topVacancies(listVacancies []Vacancy, top int) ([]Vacancy, error) {
	if top <= 0 {
		return nil, errors.New("top must be more than 0")
	}

	if top > len(listVacancies) {
		top = len(listVacancies)
	}

	topList := slices.Clone(listVacancies)

	sort.Slice(topList, func(i, j int) bool {
		return topList[i].Salary > topList[j].Salary
	})

	return topList[:top], nil
}
