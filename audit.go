package main

import (
	"context"
	"io"
	"net/http"
	"strings"
)

// Rule is one security header check. Weight sets how much the header counts
// toward the final score.
type Rule struct {
	Header   string
	Weight   int
	Validate func(string) bool
}

// Result is the audit outcome for a single URL.
type Result struct {
	URL     string   `json:"url"`
	Status  int      `json:"status"`
	Score   int      `json:"score"`
	Max     int      `json:"max"`
	Missing []string `json:"missing"`
	Err     string   `json:"error,omitempty"`
}

// Rules returns the ordered header checks. The order is fixed so reports diff
// cleanly between runs.
func Rules() []Rule {
	return []Rule{
		{
			Header: "Strict-Transport-Security",
			Weight: 3,
			Validate: func(v string) bool {
				return strings.Contains(strings.ToLower(v), "max-age=")
			},
		},
		{
			Header: "Content-Security-Policy",
			Weight: 3,
			Validate: func(v string) bool {
				v = strings.ToLower(strings.TrimSpace(v))
				return v != "" && !strings.Contains(v, "unsafe-inline")
			},
		},
		{
			Header: "X-Content-Type-Options",
			Weight: 2,
			Validate: func(v string) bool {
				return strings.EqualFold(strings.TrimSpace(v), "nosniff")
			},
		},
		{
			Header: "X-Frame-Options",
			Weight: 2,
			Validate: func(v string) bool {
				switch strings.ToUpper(strings.TrimSpace(v)) {
				case "DENY", "SAMEORIGIN":
					return true
				}
				return false
			},
		},
		{
			Header: "Referrer-Policy",
			Weight: 1,
			Validate: func(v string) bool {
				return strings.TrimSpace(v) != ""
			},
		},
		{
			Header: "Permissions-Policy",
			Weight: 1,
			Validate: func(v string) bool {
				return strings.TrimSpace(v) != ""
			},
		},
		{
			Header: "Cross-Origin-Opener-Policy",
			Weight: 1,
			Validate: func(v string) bool {
				return strings.EqualFold(strings.TrimSpace(v), "same-origin")
			},
		},
	}
}

// MaxScore is the sum of every rule weight.
func MaxScore(rules []Rule) int {
	total := 0
	for _, r := range rules {
		total += r.Weight
	}
	return total
}

// Score inspects the response headers and returns the earned score together
// with the headers that failed validation.
func Score(rules []Rule, headers http.Header) (int, []string) {
	score := 0
	missing := make([]string, 0, len(rules))
	for _, r := range rules {
		value := headers.Get(r.Header)
		if value != "" && r.Validate(value) {
			score += r.Weight
			continue
		}
		missing = append(missing, r.Header)
	}
	return score, missing
}

// Audit fetches one URL and scores its response headers.
func Audit(ctx context.Context, client *http.Client, rules []Rule, rawURL string) Result {
	res := Result{URL: rawURL, Max: MaxScore(rules), Missing: []string{}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "hadit/0.1")
	resp, err := client.Do(req)
	if err != nil {
		res.Err = err.Error()
		return res
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64*1024))
	res.Status = resp.StatusCode
	res.Score, res.Missing = Score(rules, resp.Header)
	return res
}
