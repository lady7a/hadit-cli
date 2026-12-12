package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWriteJSONEnvelope(t *testing.T) {
	results := []Result{
		{URL: "https://a.test", Status: 200, Score: 9, Max: 13, Missing: []string{"Permissions-Policy"}},
		{URL: "https://b.test", Status: 200, Score: 2, Max: 13, Missing: []string{"X-Frame-Options"}},
	}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, results, 5); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var payload struct {
		MinScore int      `json:"min_score"`
		Checked  int      `json:"checked"`
		Failing  int      `json:"failing"`
		Results  []Result `json:"results"`
	}
	if err := json.Unmarshal(buf.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if payload.MinScore != 5 || payload.Checked != 2 || payload.Failing != 1 {
		t.Fatalf("envelope = %+v", payload)
	}
	if len(payload.Results) != 2 || payload.Results[0].Score != 9 {
		t.Fatalf("results = %+v", payload.Results)
	}
}

func TestWriteTextMarksLowScores(t *testing.T) {
	results := []Result{
		{URL: "https://a.test", Score: 2, Max: 13, Missing: []string{"X-Frame-Options"}},
	}
	var buf bytes.Buffer
	if err := WriteText(&buf, results, 5); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "\tlow") {
		t.Fatalf("missing low marker: %q", out)
	}
	if !strings.Contains(out, "1 checked, 1 below min-score 5") {
		t.Fatalf("missing summary: %q", out)
	}
}
