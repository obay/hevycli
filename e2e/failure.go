package e2e

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// This file writes the text of the two failures that start from account data:
// a command that failed and a request that failed. It has no build tag, so a
// normal "go test ./..." tests it.

type object = map[string]any

// errorCode is what an error code of the CLI looks like, such as NOT_FOUND.
var errorCode = regexp.MustCompile(`^[A-Z][A-Z_]*$`)

// failure describes a command that should have succeeded: its name, exit code
// and, from -o json, its error code. It leaves out the arguments and the
// message, because both can hold an exercise name or an ID.
func failure(args []string, res Result) string {
	text := fmt.Sprintf("hevycli %s: exit code %d", strings.Join(args[:min(2, len(args))], " "), res.ExitCode)
	var body struct {
		Error struct{ Code string }
	}
	if json.Unmarshal([]byte(res.Stderr), &body) == nil && errorCode.MatchString(body.Error.Code) {
		text += " (" + body.Error.Code + ")"
	}
	return text + "; run it by hand to see the message"
}

// route is path with every ID replaced, so that it is safe to print.
func route(path string) string {
	path, query, hasQuery := strings.Cut(path, "?")
	parts := strings.Split(path, "/") // "", collection, ID or "events"
	for i := 2; i < len(parts); i++ {
		if parts[i] != "events" {
			parts[i] = "<id>"
		}
	}
	path = strings.Join(parts, "/")
	if hasQuery {
		path += "?" + query
	}
	return path
}

// requestError describes a failed GET. A *url.Error repeats the whole URL, so
// only its cause is kept.
func requestError(path string, err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		err = urlErr.Err
	}
	return fmt.Errorf("GET %s: %w", route(path), err)
}

// apiClient reads the API. It has no method that sends anything but GET.
type apiClient struct {
	base, key string
	limit     *rateLimit
}

func (c apiClient) fetch(path string) (object, error) {
	var status int
	var statusText string
	var body []byte
	err := c.limit.do(func() (outcome, error) {
		req, err := http.NewRequest(http.MethodGet, c.base+path, nil)
		if err != nil {
			return answered, requestError(path, err)
		}
		req.Header.Set("api-key", c.key)
		client := http.Client{Timeout: 30 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return unreachable, requestError(path, err)
		}
		body, err = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return unreachable, requestError(path, err)
		}
		status, statusText = resp.StatusCode, resp.Status
		if status == http.StatusTooManyRequests {
			return limited, nil
		}
		return answered, nil
	})
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("GET %s: the API answered %s", route(path), statusText)
	}
	var v object
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, requestError(path, err)
	}
	return v, nil
}
