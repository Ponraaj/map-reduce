package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Ponraaj/map-reduce/internal/mapper"
	"github.com/Ponraaj/map-reduce/internal/reducer"
)

func main() {
	startTime := time.Now()
	dir := "data"
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("error reading from dir %v: %v\n", dir, err)
	}

	files := make([]string, 0)
	for _, entry := range entries {
		files = append(files, entry.Name())
	}

	// Mapping
	var store []mappper.KeyValue

	for _, file := range files {
		fileName := fmt.Sprintf("%s/%s", dir, file)
		kv, err := mappper.Map(fileName)
		if err != nil {
			log.Fatal(err.Error())
		}
		store = append(store, kv...)
	}

	// Grouping
	groups := make(map[string][]int)

	for _, kv := range store {
		groups[kv.Key] = append(groups[kv.Key], kv.Value)
	}

	// Reducing
	mpp := make(map[string]int)
	for word, cnt := range groups {
		mpp[word] = reducer.Reduce(cnt)
	}

	outputFile, err := os.OpenFile("output.txt", os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		log.Fatalf("error producing the output file: %v\n", err)
	}
	defer outputFile.Close()

	for word, cnt := range mpp {
		fmt.Fprintf(outputFile, "%s : %d\n", word, cnt)
	}

	fmt.Println("Done!")
	fmt.Printf("Completed in %v\n", time.Since(startTime).Microseconds())
}
