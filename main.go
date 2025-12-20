package main

import (
	"fmt"
	"hash/fnv"
	"log"
	"os"
	"sync"
	"time"

	"github.com/Ponraaj/map-reduce/internal/mapper"
	// "github.com/Ponraaj/map-reduce/internal/reducer"
)

func getReducerIndex(word string, numReducers int) int {
	h := fnv.New32a()
	h.Write([]byte(word))
	return int(h.Sum32()) % numReducers
}

const (
	numReducers = 4
	batchSize   = 100
)

func Run() {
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

	mapCh := make(chan map[string]int, len(files))

	reduceChans := make([]chan map[string]int, numReducers)

	for i := range numReducers {
		reduceChans[i] = make(chan map[string]int, 100)
	}

	finalCh := make(chan map[string]int, numReducers)

	var reduceWg sync.WaitGroup
	reduceWg.Add(numReducers)

	for i := range numReducers {
		go func(id int, ch <-chan map[string]int) {
			defer reduceWg.Done()

			mpp := make(map[string]int)

			for kv := range ch {
				for word, cnt := range kv {
					mpp[word] += cnt
				}
			}

			finalCh <- mpp
		}(i, reduceChans[i])
	}

	var mapperWg sync.WaitGroup

	for _, file := range files {
		mapperWg.Add(1)
		go func(file string) {
			defer mapperWg.Done()
			path := fmt.Sprintf("%s/%s", dir, file)
			kv, err := mappper.Map(path)
			if err != nil {
				log.Fatalf("error processing %s : %v", path, err)
			}
			mapCh <- kv
		}(file)
	}

	go func() {
		mapperWg.Wait()
		close(mapCh)
	}()

	batches := make([]map[string]int, numReducers)
	for i := range batches {
		batches[i] = make(map[string]int)
	}

	for partials := range mapCh {
		for word, cnt := range partials {
			idx := getReducerIndex(word, numReducers)
			batches[idx][word] += cnt

			if len(batches[idx]) >= batchSize {
				reduceChans[idx] <- batches[idx]
				batches[idx] = make(map[string]int)
			}

		}
	}

	for i := range batches {
		if len(batches[i]) > 0 {
			reduceChans[i] <- batches[i]
		}
	}

	for i := range numReducers {
		close(reduceChans[i])
	}

	go func() {
		reduceWg.Wait()
		close(finalCh)
	}()

	mpp := make(map[string]int)
	for part := range finalCh {
		for word, cnt := range part {
			mpp[word] = cnt
		}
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

func main() {
	Run()
}
