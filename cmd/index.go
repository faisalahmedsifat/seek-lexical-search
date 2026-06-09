package cmd

import (
	"flag"
	"log"
	"os"
	"seek/internal/engine"
)

func RunIndex() {
	// seek index --path=./index

	fs := flag.NewFlagSet("index", flag.ExitOnError)
	path := fs.String("path", "", "path to index")

	fs.Parse(os.Args[2:])

	if *path == "" {
		log.Fatal("Missing required flag: --path")
		log.Fatal("Usage: seek index --path=<path>")
		os.Exit(1)
	}

	var idxEngine engine.SearchEngine
	idxEngine = engine.NewTFIDFEngine("./seek.db")

	err := idxEngine.IndexDirectory(*path)
	if err != nil {
		log.Fatalf("Failed to index directory: %v", err)
	}

}
