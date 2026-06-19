package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// ReadURLs scans newline separated targets, skipping blank lines and comments.
func ReadURLs(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	urls := make([]string, 0, 16)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return urls, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hadit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	minScore := fs.Int("min-score", 3, "lowest acceptable score per URL")
	timeout := fs.Duration("timeout", 10*time.Second, "timeout per request")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: hadit urls.txt [--min-score N] [--json]")
		return exitUsage
	}
	file, err := os.Open(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "open list: %v\n", err)
		return exitUsage
	}
	defer file.Close()
	urls, err := ReadURLs(file)
	if err != nil {
		fmt.Fprintf(stderr, "read list: %v\n", err)
		return exitUsage
	}
	if len(urls) == 0 {
		fmt.Fprintln(stderr, "list contains no URLs")
		return exitUsage
	}
	rules := Rules()
	client := &http.Client{Timeout: *timeout}
	results := make([]Result, 0, len(urls))
	for _, target := range urls {
		results = append(results, Audit(context.Background(), client, rules, target))
	}
	if *asJSON {
		err = WriteJSON(stdout, results, *minScore)
	} else {
		err = WriteText(stdout, results, *minScore)
	}
	if err != nil {
		fmt.Fprintf(stderr, "write report: %v\n", err)
		return exitUsage
	}
	if Failing(results, *minScore) > 0 {
		return exitFail
	}
	return exitOK
}
