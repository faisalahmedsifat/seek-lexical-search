package engine

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"sync"
)

type TFIDFEngine struct {
	IndexPath string
	Mu        sync.RWMutex
	Data      map[string]map[string]float64
	Files     map[string]bool
}

func NewTFIDFEngine(indexPath string) *TFIDFEngine {
	return &TFIDFEngine{
		IndexPath: indexPath,
		Data:      make(map[string]map[string]float64),
		Files:     make(map[string]bool),
	}
}

func (e *TFIDFEngine) IndexDirectory(dirPath string) error {
	log.Printf("Indexing directory: %s", dirPath)

	pathsChan := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		errChan <- e.DiscoverFiles(dirPath, pathsChan)
		close(pathsChan)
	}()

	for path := range pathsChan {
		log.Printf("Indexing file: %s", path)
		if err := e.indexFile(path); err != nil {
			log.Printf("Error indexing file: %s", path)
			continue
		}
	}

	if err := <-errChan; err != nil {
		return err
	}

	if err := e.save(); err != nil {
		return err
	}

	return nil
}

func (e *TFIDFEngine) Search(query string) ([]Result, error) {
	queryTokens := Tokenize(query)
	if len(queryTokens) == 0 {
		return nil, nil
	}

	fileScores := make(map[string]float64)

	e.Mu.RLock()
	totalDocuments := float64(len(e.Files))

	if totalDocuments == 0 {
		return nil, nil
	}

	for _, token := range queryTokens {
		matchingFiles, exists := e.Data[token]
		if !exists {
			continue
		}
		docsWithTerm := float64(len(matchingFiles))
		idf := math.Log(totalDocuments / docsWithTerm)

		for filepath, tf := range matchingFiles {
			tfIdf := tf * idf
			fileScores[filepath] += tfIdf
		}
	}
	e.Mu.RUnlock()

	var results []Result
	for filepath, score := range fileScores {
		results = append(results, Result{
			Filepath: filepath,
			Score:    score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results, nil

}

func (e *TFIDFEngine) Load() error {
	file, err := os.Open(e.IndexPath)
	if err != nil {
		return err
	}
	defer file.Close()

	e.Mu.Lock()
	defer e.Mu.Unlock()
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(e); err != nil {
		return fmt.Errorf("failed to decode index: %w", err)
	}

	return nil
}

func (e *TFIDFEngine) indexFile(path string) error {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	tokens := Tokenize(string(bytes))

	e.Mu.Lock()
	defer e.Mu.Unlock()
	for _, token := range tokens {
		if e.Data[token] == nil {
			e.Data[token] = make(map[string]float64)
		}
		e.Data[token][path]++
	}
	return nil
}

func (e *TFIDFEngine) save() error {
	e.Mu.RLock()
	defer e.Mu.RUnlock()

	file, err := os.Create(e.IndexPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(e); err != nil {
		return err
	}

	return nil
}
