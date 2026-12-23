package e2e

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// This file writes the text of the two failures that start from account data:
// a command that failed and a request that failed. It has no build tag, so a
// normal "go test ./..." tests it.

type object = map[string]any

// failure describes a command that should have succeeded.
func failure(args []string, res Result, key string) string {
	// An error message comes from the API or the CLI, not from the account.
	return fmt.Sprintf("hevycli %s: exit code %d: %s", args[0]+" "+args[min(1, len(args)-1)], res.ExitCode,
		strings.ReplaceAll(res.Stderr, key, "<api key>"))
}

// apiClient reads the API. It has no method that sends anything but GET.
type apiClient struct{ base, key string }

func (c apiClient) fetch(path string) (object, error) {
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequest(http.MethodGet, c.base+path, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("api-key", c.key)
		client := http.Client{Timeout: 30 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("GET %s: %v", path, err)
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("GET %s: %v", path, err)
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 4 {
			time.Sleep(time.Duration(attempt) * 5 * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("GET %s: the API answered %s", path, resp.Status)
		}
		var v object
		if err := json.Unmarshal(body, &v); err != nil {
			return nil, fmt.Errorf("GET %s: %v", path, err)
		}
		return v, nil
	}
}
