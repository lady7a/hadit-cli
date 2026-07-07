package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadURLsSkipsNoise(t *testing.T) {
	input := "# staging\n\nhttps://a.test\n   https://b.test  \n"
	urls, err := ReadURLs(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ReadURLs: %v", err)
	}
	if len(urls) != 2 || urls[0] != "https://a.test" || urls[1] != "https://b.test" {
		t.Fatalf("urls = %v", urls)
	}
}

func TestReadURLsLongLine(t *testing.T) {
	long := "https://a.test/" + strings.Repeat("a", 200000)
	urls, err := ReadURLs(strings.NewReader(long))
	if err != nil {
		t.Fatalf("ReadURLs: %v", err)
	}
	if len(urls) != 1 || urls[0] != long {
		t.Fatalf("scanner dropped a long line")
	}
}

func TestRunRejectsEmptyList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "urls.txt")
	if err := os.WriteFile(path, []byte("\n# only comments\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{path}, &out, &errBuf); code != exitUsage {
		t.Fatalf("code = %d, want %d", code, exitUsage)
	}
}

func TestRunRequiresListArgument(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run(nil, &out, &errBuf); code != exitUsage {
		t.Fatalf("code = %d, want %d", code, exitUsage)
	}
}
