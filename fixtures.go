package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func loadFixture(name string) (string, error) {
	// Accept a direct file path
	if strings.Contains(name, "/") || strings.Contains(name, ".") {
		data, err := os.ReadFile(name)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	// Otherwise look in testdata/
	path := filepath.Join("testdata", name+".txt")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("no fixture %q (tried %s): %w", name, path, err)
	}
	return string(data), nil
}

func listFixtures() {
	paths, _ := filepath.Glob("testdata/*.txt")
	names := make([]string, 0, len(paths))
	for _, p := range paths {
		names = append(names, strings.TrimSuffix(filepath.Base(p), ".txt"))
	}
	sort.Strings(names)
	fmt.Println("Available fixtures (testdata/*.txt):")
	for _, n := range names {
		fmt.Printf("  %s\n", n)
	}
}
