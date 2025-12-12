package mappper

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type KeyValue struct {
	Key   string
	Value int
}

func Map(fileName string) ([]KeyValue, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	mpp := []KeyValue{}
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		word := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if word != "" {
			mpp = append(mpp, KeyValue{Key: word, Value: 1})
		}

	}

	return mpp, nil
}
