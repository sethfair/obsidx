package embed

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// LocalEmbedder provides a deterministic, dependency-free fallback for
// installations that do not have Ollama available. It uses signed feature
// hashing, so the same text produces the same normalized vector on every host.
// This is lexical retrieval, not a neural semantic embedding; use Ollama for
// higher-quality semantic recall when it is available.
type LocalEmbedder struct {
	dimension int
}

func NewLocalEmbedder(dimension int) *LocalEmbedder {
	if dimension < 1 {
		dimension = 384
	}
	return &LocalEmbedder{dimension: dimension}
}

func (l *LocalEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("cannot embed empty text")
	}

	vector := make([]float32, l.dimension)
	tokens := tokenize(text)
	for i, token := range tokens {
		addFeature(vector, token, 1)
		if i > 0 {
			addFeature(vector, tokens[i-1]+" "+token, 1)
		}
	}

	var norm float64
	for _, value := range vector {
		norm += float64(value * value)
	}
	if norm == 0 {
		return nil, fmt.Errorf("text produced an empty feature vector")
	}
	scale := float32(1 / math.Sqrt(norm))
	for i := range vector {
		vector[i] *= scale
	}
	return vector, nil
}

func (l *LocalEmbedder) Dimension() int { return l.dimension }

func (l *LocalEmbedder) ModelName() string {
	return fmt.Sprintf("local-hash-%d", l.dimension)
}

func (l *LocalEmbedder) Ping(context.Context) error { return nil }

func tokenize(text string) []string {
	text = strings.ToLower(text)
	var b strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Fields(b.String())
}

func addFeature(vector []float32, feature string, value float32) {
	h := fnv.New32a()
	_, _ = h.Write([]byte(feature))
	index := int(h.Sum32() % uint32(len(vector)))
	if h.Sum32()&1 == 0 {
		vector[index] += value
	} else {
		vector[index] -= value
	}
}
