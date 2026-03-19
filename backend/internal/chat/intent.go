package chat

import (
	"context"
	"log"
	"math"

	"github.com/cto/ai-chat/internal/agent"
)

// IntentEmbedder embeds text into a float32 vector.
type IntentEmbedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// cosineSim returns the cosine similarity between two vectors (value in [-1, 1]).
func cosineSim(a, b []float32) float32 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return float32(dot / (math.Sqrt(normA) * math.Sqrt(normB)))
}

// RouteByEmbedding finds the best matching agent for the given message using
// cosine similarity between the message embedding and each agent's description embedding.
// Returns the best agent and its score. Returns nil if no agent exceeds the threshold
// or if all agents have empty descriptions.
func RouteByEmbedding(ctx context.Context, embedder IntentEmbedder, agents []agent.Agent, message string, threshold float32) (*agent.Agent, float32, error) {
	// Filter to agents that have descriptions
	var candidates []agent.Agent
	for _, a := range agents {
		if a.Description != "" {
			candidates = append(candidates, a)
		}
	}
	if len(candidates) == 0 {
		return nil, 0, nil
	}

	queryVec, err := embedder.Embed(ctx, message)
	if err != nil {
		return nil, 0, err
	}

	var bestAgent *agent.Agent
	var bestScore float32 = -1

	for i := range candidates {
		agentVec, err := embedder.Embed(ctx, candidates[i].Description)
		if err != nil {
			continue
		}
		score := cosineSim(queryVec, agentVec)
		log.Printf("intent routing: agent=%q score=%.4f", candidates[i].Name, score)
		if score > bestScore {
			bestScore = score
			bestAgent = &candidates[i]
		}
	}

	log.Printf("intent routing: best=%q score=%.4f threshold=%.2f", bestAgent.Name, bestScore, threshold)
	if bestAgent == nil || bestScore < threshold {
		return nil, bestScore, nil
	}
	return bestAgent, bestScore, nil
}
