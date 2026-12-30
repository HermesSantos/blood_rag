package model

type Chunk struct {
	Source    string
	SourceURL string
	Content   string
	Embedding []float32
}

type Hit struct {
	ID         int64   `json:"id"`
	SourcePath string  `json:"source_path"`
	SourceURL  string  `json:"source_url"`
	Title      string  `json:"title"`
	Heading    string  `json:"heading"`
	Content    string  `json:"content"`
	Score      float64 `json:"score"`
}

type Rank struct {
	Index int
	Score float64
}
