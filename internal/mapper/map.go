package mappper

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Map(fileName string) (map[string]int, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	mpp := make(map[string]int)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		word := strings.ToLower(strings.TrimSpace(scanner.Text()))
		word = strings.Trim(word, ",.?`~'\"/\\[](){}:;")
		if word != "" {
			mpp[word]++
		}

	}

	return mpp, nil
}
