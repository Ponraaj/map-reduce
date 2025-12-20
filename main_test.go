package main

import "testing"

func Benchmark(b *testing.B) {
	for range b.N {
		Run()
	}
}
