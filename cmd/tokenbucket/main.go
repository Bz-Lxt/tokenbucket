package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/Bz-Lxt/tokenbucket"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: tokenbucket N")
		os.Exit(1)
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n < 0 {
		fmt.Fprintln(os.Stderr, "N must be a non-negative integer")
		os.Exit(1)
	}
	b, err := tokenbucket.New(10, 2)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ok := 0
	for i := 0; i < n; i++ {
		if b.Allow() {
			ok++
		}
	}
	fmt.Println(ok)
}
