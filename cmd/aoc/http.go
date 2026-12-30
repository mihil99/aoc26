package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// AoC asks automated tools to identify themselves; keep it generic.
const userAgent = "aoc26-go-speedrun-cli (personal use)"

func session() (string, error) {
	if s := os.Getenv("AOC_SESSION"); s != "" {
		return s, nil
	}
	b, err := os.ReadFile(".session")
	if err != nil {
		return "", fmt.Errorf("no session cookie: set AOC_SESSION or put it in .session")
	}
	return strings.TrimSpace(string(b)), nil
}

var client = &http.Client{Timeout: 15 * time.Second}

func do(method, url, body string) ([]byte, error) {
	s, err := session()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", "session="+s)
	req.Header.Set("User-Agent", userAgent)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: %s: %s", method, url, resp.Status, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func fetch(url string) ([]byte, error)      { return do(http.MethodGet, url, "") }
func post(url, form string) ([]byte, error) { return do(http.MethodPost, url, form) }
