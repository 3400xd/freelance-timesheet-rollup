package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type projectTotal struct {
	name    string
	minutes int
}

func readTotals(scanner *bufio.Scanner) (map[string]int, error) {
	totals := make(map[string]int)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			return nil, fmt.Errorf("line %d: blank input is not valid; expected project,minutes", lineNumber)
		}

		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d: expected project,minutes", lineNumber)
		}

		project := strings.TrimSpace(parts[0])
		if project == "" {
			return nil, fmt.Errorf("line %d: project name cannot be empty", lineNumber)
		}

		minutesText := strings.TrimSpace(parts[1])
		minutes, err := strconv.Atoi(minutesText)
		if err != nil {
			return nil, fmt.Errorf("line %d: minutes %q must be an integer", lineNumber, minutesText)
		}
		if minutes <= 0 {
			return nil, fmt.Errorf("line %d: minutes must be greater than zero", lineNumber)
		}

		totals[project] += minutes
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading input: %w", err)
	}
	return totals, nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	totals, err := readTotals(scanner)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(totals) == 0 {
		return
	}

	projects := make([]projectTotal, 0, len(totals))
	grandTotal := 0
	for name, minutes := range totals {
		projects = append(projects, projectTotal{name: name, minutes: minutes})
		grandTotal += minutes
	}
	sort.Slice(projects, func(i, j int) bool {
		if projects[i].minutes != projects[j].minutes {
			return projects[i].minutes > projects[j].minutes
		}
		return projects[i].name < projects[j].name
	})

	for _, project := range projects {
		fmt.Printf("%s,%d\n", project.name, project.minutes)
	}
	fmt.Printf("Grand total,%d\n", grandTotal)
}
