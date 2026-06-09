package main

import (
	"fmt"
	"os"
	"seek/cmd"
)

func main() {
	if len(os.Args) < 2 {
		PrintUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "index":
		cmd.RunIndex()
	case "search":
		cmd.RunSearch()
	default:
		PrintUsage()
		os.Exit(1)
	}
}

func PrintUsage() {
	fmt.Println("Usage: seek index <index>")
	fmt.Println("Usage: seek search <search>")
	os.Exit(1)
}
