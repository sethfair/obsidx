package embed

import (
	"context"
	"testing"
)

func TestLocalEmbedderIsDeterministicAndNormalized(t *testing.T) {
	e := NewLocalEmbedder(32)
	first, err := e.Embed(context.Background(), "Approval workflow needs human review")
	if err != nil {
		t.Fatal(err)
	}
	second, err := e.Embed(context.Background(), "Approval workflow needs human review")
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 32 || e.Dimension() != 32 {
		t.Fatalf("dimension = %d, want 32", len(first))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("embedding is not deterministic at index %d", i)
		}
	}
	if got := cosineNorm(first); got < 0.999 || got > 1.001 {
		t.Fatalf("norm = %f, want approximately 1", got)
	}
}

func TestLocalEmbedderSeparatesDifferentText(t *testing.T) {
	e := NewLocalEmbedder(64)
	a, _ := e.Embed(context.Background(), "human approval workflow")
	b, _ := e.Embed(context.Background(), "database replication failure")
	if cosine(a, b) >= 0.99 {
		t.Fatalf("unrelated text has near-identical vectors: cosine=%f", cosine(a, b))
	}
}

func cosineNorm(v []float32) float32 { return cosine(v, v) }

func cosine(a, b []float32) float32 {
	var dot, na, nb float32
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / float32Sqrt(na*nb)
}

func float32Sqrt(v float32) float32 {
	// Newton iteration keeps this test dependency-free.
	x := v
	if x == 0 {
		return 0
	}
	for i := 0; i < 12; i++ {
		x = (x + v/x) / 2
	}
	return x
}
