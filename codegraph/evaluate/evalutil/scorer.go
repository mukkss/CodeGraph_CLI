package evalutil

import (
	"math"
)

// Precision calculates TP / (TP + FP)
func Precision(predicted, actual []string) float64 {
	if len(predicted) == 0 {
		if len(actual) == 0 {
			return 1.0
		}
		return 0.0
	}

	tp := 0
	actualMap := make(map[string]bool)
	for _, a := range actual {
		actualMap[a] = true
	}

	for _, p := range predicted {
		if actualMap[p] {
			tp++
		}
	}

	return float64(tp) / float64(len(predicted))
}

// Recall calculates TP / (TP + FN)
func Recall(predicted, actual []string) float64 {
	if len(actual) == 0 {
		return 1.0
	}

	tp := 0
	actualMap := make(map[string]bool)
	for _, a := range actual {
		actualMap[a] = true
	}

	predictedMap := make(map[string]bool)
	for _, p := range predicted {
		predictedMap[p] = true
	}

	for a := range actualMap {
		if predictedMap[a] {
			tp++
		}
	}

	return float64(tp) / float64(len(actual))
}

// F1Score calculates the harmonic mean of precision and recall
func F1Score(predicted, actual []string) float64 {
	p := Precision(predicted, actual)
	r := Recall(predicted, actual)

	if p+r == 0 {
		return 0.0
	}

	return 2 * (p * r) / (p + r)
}

// ComputeMRR calculates Mean Reciprocal Rank for a single query
func ComputeMRR(correct string, results []string) float64 {
	for i, r := range results {
		if r == correct {
			return 1.0 / float64(i+1)
		}
	}
	return 0.0
}

// TokenEfficiency measures percentage of tokens saved
func TokenEfficiency(rawTokens, graphTokens int) float64 {
	if rawTokens <= 0 {
		return 0.0
	}
	ratio := float64(graphTokens) / float64(rawTokens)
	reduction := (1.0 - ratio) * 100.0
	return math.Round(reduction*100) / 100 // Round to 2 decimal places
}

// Round rounds a float to n decimal places
func Round(val float64, n int) float64 {
	p := math.Pow(10, float64(n))
	return math.Round(val*p) / p
}

// EstimateTokens calculates a rough token count based on character count / 4.
func EstimateTokens(s string) int {
	return len(s) / 4
}
