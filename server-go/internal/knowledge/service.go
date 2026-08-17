package knowledge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Service struct {
	repo       *Repository
	aiBaseURL  string
	httpClient *http.Client
}

func NewService(repo *Repository, aiBaseURL string) *Service {
	return &Service{
		repo:      repo,
		aiBaseURL: aiBaseURL,
		// Embedding generation sits on the hot RAG path — every chat message
		// that triggers knowledge retrieval makes an embedding HTTP call to
		// the AI service. A dedicated client with a tuned connection pool
		// reuses TCP connections instead of paying a TCP+TLS handshake on
		// every request. MaxIdleConnsPerHost matches MaxIdleConns because
		// this client talks to a single host (the AI service); leaving it at
		// the default of 2 would cap reuse and force the rest to be torn
		// down and re-established under concurrent chat load.
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        25,
				MaxIdleConnsPerHost: 25,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

type EmbeddingRequest struct {
	Texts []string `json:"texts"`
}

type EmbeddingResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
}

type RAGSearchRequest struct {
	Query  string `json:"query"`
	UserID int64  `json:"user_id"`
	Limit  int    `json:"limit"`
}

type RAGSearchResponse struct {
	Chunks []RAGChunk `json:"chunks"`
}

type RAGChunk struct {
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
	SourceID int64   `json:"source_id"`
}

func (s *Service) CreateSource(userID int64, title, description, sourceType, language string) (*KnowledgeSource, error) {
	source := &KnowledgeSource{
		UserID:      userID,
		Title:       title,
		Description: description,
		SourceType:  sourceType,
		Language:    language,
	}
	if err := s.repo.CreateSource(source); err != nil {
		return nil, fmt.Errorf("create source: %w", err)
	}
	return source, nil
}

func (s *Service) GetSource(id, userID int64) (*KnowledgeSource, error) {
	return s.repo.GetSourceByIDAndUser(id, userID)
}

func (s *Service) ListSources(userID int64, limit, offset int) ([]KnowledgeSource, error) {
	return s.repo.ListSourcesByUser(userID, limit, offset)
}

// CountTotalChunks returns the sum of chunk_count across all of a user's
// knowledge sources via a single SQL aggregate, avoiding a full-table scan in
// the application layer.
func (s *Service) CountTotalChunks(userID int64) (int, error) {
	return s.repo.CountChunksByUser(userID)
}

func (s *Service) DeleteSource(id, userID int64) error {
	return s.repo.DeleteSource(id, userID)
}

func (s *Service) ImportContent(sourceID, userID int64, content string) error {
	_, err := s.repo.GetSourceByIDAndUser(sourceID, userID)
	if err != nil {
		return fmt.Errorf("source not found or access denied: %w", err)
	}

	chunks := splitIntoChunks(content, 500)

	embeddings, err := s.generateEmbeddings(chunks)
	if err != nil {
		return fmt.Errorf("generate embeddings: %w", err)
	}

	knowledgeChunks := make([]KnowledgeChunk, len(chunks))
	for i, chunk := range chunks {
		knowledgeChunks[i] = KnowledgeChunk{
			SourceID:  sourceID,
			Content:   chunk,
			Embedding: formatEmbedding(embeddings[i]),
		}
	}

	if err := s.repo.CreateChunks(knowledgeChunks); err != nil {
		return fmt.Errorf("create chunks: %w", err)
	}

	if err := s.repo.UpdateSourceChunkCount(sourceID, len(chunks)); err != nil {
		return fmt.Errorf("update chunk count: %w", err)
	}

	return nil
}

func (s *Service) Search(query string, userID int64, limit int) ([]RAGChunk, error) {
	embeddings, err := s.generateEmbeddings([]string{query})
	if err != nil {
		return nil, fmt.Errorf("generate query embedding: %w", err)
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding generated")
	}

	chunks, scores, err := s.repo.SearchSimilarChunksByUser(userID, embeddings[0], limit)
	if err != nil {
		return nil, fmt.Errorf("search chunks: %w", err)
	}

	results := make([]RAGChunk, len(chunks))
	for i, chunk := range chunks {
		results[i] = RAGChunk{
			Content:  chunk.Content,
			Score:    scores[i], // cosine distance from pgvector (0 = identical)
			SourceID: chunk.SourceID,
		}
	}

	return results, nil
}

func (s *Service) generateEmbeddings(texts []string) ([][]float32, error) {
	reqBody := EmbeddingRequest{Texts: texts}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := s.httpClient.Post(s.aiBaseURL+"/api/embeddings", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("call ai service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ai service error: %s", string(respBody))
	}

	var embResp EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&embResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return embResp.Embeddings, nil
}

// formatEmbedding serializes a float32 vector into the bracket notation
// pgvector expects (e.g. "[0.1,0.2,...]"). Reuses the repository's serializer
// so the stored format matches the query-side format used in vector search.
func formatEmbedding(e []float32) string {
	return fmt.Sprintf("[%s]", float32SliceToString(e))
}

func splitIntoChunks(text string, maxLen int) []string {
	paragraphs := strings.Split(text, "\n\n")
	var chunks []string
	// Use a strings.Builder instead of repeated += concatenation. The latter
	// is O(n^2) in the number of paragraphs because each += may copy the
	// entire accumulated string. For large imports (hundreds of paragraphs)
	// this matters on the knowledge-import path.
	var current strings.Builder

	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		if current.Len() > 0 && current.Len()+2+len(p) > maxLen {
			chunks = append(chunks, current.String())
			current.Reset()
			current.WriteString(p)
		} else {
			if current.Len() > 0 {
				current.WriteString("\n\n")
			}
			current.WriteString(p)
		}
	}

	if current.Len() > 0 {
		chunks = append(chunks, current.String())
	}

	if len(chunks) == 0 && text != "" {
		chunks = []string{text}
	}

	return chunks
}
