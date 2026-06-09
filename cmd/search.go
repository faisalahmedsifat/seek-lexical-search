package cmd

import (
	"flag"
	"fmt"
	"log"
	"os"
	"seek/internal/engine"
)

func RunSearch() {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	query := fs.String("query", "", "query to search")

	fs.Parse(os.Args[2:])

	if *query == "" {
		log.Fatal("Missing required flag: --query")
		log.Fatal("Usage: seek search --query=<query>")
		os.Exit(1)
	}

	fmt.Println("Searching for:", *query)

	var idxEngine engine.SearchEngine
	idxEngine = engine.NewTFIDFEngine("./seek.db")
	if tfidf, ok := idxEngine.(*engine.TFIDFEngine); ok {
		err := tfidf.Load()
		if err != nil {
			log.Fatalf("Failed to load index data: %v", err)
		}
	}

	results, err := idxEngine.Search(*query)
	if err != nil {
		log.Fatalf("Failed to search: %v \nResults: %v", err, results)
		os.Exit(1)
	}
	// 4. Render the results nicely to the terminal
	if len(results) == 0 {
		fmt.Println("🔍 No matching files found.")
		return
	}

	fmt.Printf("Found %d matching assets:\n", len(results))
	fmt.Println("--------------------------------------------------------------------------------")
	for i, res := range results {
		// Print out the top matches with their mathematical relevance weightings
		fmt.Printf("[%d] Score: %6.2f  ->  %s\n", i+1, res.Score, res.Filepath)
	}
	fmt.Println("--------------------------------------------------------------------------------")
}
