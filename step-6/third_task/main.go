package main

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

func fetchStudentMark(name string) (int, error) {
	resp, err := http.Get("http://localhost:8082/mark?name=" + name)
	if err != nil {
		return 0, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("Оценка студента %s не может быть получена! (HTTP: %d)", name, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(strings.TrimSpace(string(body)))
}

func BestStudents(names []string) (string, error) {
	data := map[string]int{}

	sum := 0
	for _, name := range names {
		mark, err := fetchStudentMark(name)
		if err != nil {
			return "", err
		}

		data[name] = mark
		sum += mark
	}

	average := sum / len(names)

	bestStudents := []string{}

	for name, mark := range data {
		if mark > average {
			bestStudents = append(bestStudents, name)
		}
	}

	slices.Sort(bestStudents)

	resultString := strings.Join(bestStudents, ",")

	return resultString, nil

}
