package main

import (
	"encoding/json"
	"fmt"
	"io"
)

// Failing counts results that scored below the threshold or failed to load.
func Failing(results []Result, minScore int) int {
	count := 0
	for _, r := range results {
		if r.Err != "" || r.Score < minScore {
			count++
		}
	}
	return count
}

// WriteText prints one block per URL plus a closing summary line.
func WriteText(w io.Writer, results []Result, minScore int) error {
	for _, r := range results {
		if r.Err != "" {
			if _, err := fmt.Fprintf(w, "%s\terror: %s\n", r.URL, r.Err); err != nil {
				return err
			}
			continue
		}
		status := "ok"
		if r.Score < minScore {
			status = "low"
		}
		if _, err := fmt.Fprintf(w, "%s\t%d/%d\t%s\n", r.URL, r.Score, r.Max, status); err != nil {
			return err
		}
		for _, name := range r.Missing {
			if _, err := fmt.Fprintf(w, "  missing %s\n", name); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "%d checked, %d below min-score %d\n", len(results), Failing(results, minScore), minScore)
	return err
}

// WriteJSON emits the full report so other tools can consume it.
func WriteJSON(w io.Writer, results []Result, minScore int) error {
	payload := struct {
		MinScore int      `json:"min_score"`
		Checked  int      `json:"checked"`
		Failing  int      `json:"failing"`
		Results  []Result `json:"results"`
	}{
		MinScore: minScore,
		Checked:  len(results),
		Failing:  Failing(results, minScore),
		Results:  results,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}
