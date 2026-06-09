package engine

import (
	"io/fs"
	"log"
	"path/filepath"
)

func (e *TFIDFEngine) DiscoverFiles(dirPath string, pathsChan chan string) error {
	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			dirName := d.Name()
			if dirName == ".DS_Store" || dirName == "node_modules" || dirName == "vendor" || dirName == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		e.Mu.Lock()
		e.Files[path] = true
		e.Mu.Unlock()

		log.Printf("Discovered file: %s", path)
		pathsChan <- path
		return nil
	})

	return err
}
