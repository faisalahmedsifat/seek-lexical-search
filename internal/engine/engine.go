package engine

type Result struct {
	Filepath string  `json:"file_path"`
	Score    float64 `json:"score"`
}

type SearchEngine interface {
	IndexDirectory(dirPath string) error
	Search(query string) ([]Result, error)
}
