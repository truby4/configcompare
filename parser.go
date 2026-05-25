package main

import (
	"fmt"
	"os"
	"strings"
)

func parseFile(p string) (map[string]string, error) {
	// read file
	dat, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	// make a map where the value is the last param
	// the key is everything before, so need to split from the comma
	m := make(map[string]string)

	lines := strings.Split(string(dat), "\n")

	// Check make sure first line is "0128;"
	first_line := strings.TrimSpace(lines[0])
	if first_line != "0128;" {
		return nil, fmt.Errorf("parsing file: no 0128; %s", lines[0])
	}

	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		line = strings.TrimSuffix(line, ";")

		idx := strings.LastIndex(line, ",")
		if idx == -1 {
			return nil, fmt.Errorf("parsing file: no comma found %s", line)
		}

		value := strings.TrimPrefix(line[idx:], ",")

		m[line[:idx]] = value
	}

	return m, nil
}
