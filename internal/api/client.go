package api

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vladimirkhoetsyan/mspt-cli/internal/config"
)

const (
	userAgent  = "mspt-cli"
	apiPrefix  = "/api/v1"
	timeout    = 30 * time.Second
)

// Client is the HTTP client for the MSP Trigger API.
type Client struct {
	baseURL    string
	token      string
	scannerKey string
	httpClient *http.Client
	verbose    bool
}

// NewClient creates an API client from the loaded config.
func NewClient(cfg *config.Config) *Client {
	return &Client{
		baseURL:    strings.TrimRight(cfg.EffectiveAPIURL(), "/"),
		token:      cfg.Token(),
		scannerKey: cfg.ScannerAPIKey(),
		httpClient: &http.Client{Timeout: timeout},
	}
}

// SetVerbose enables HTTP request/response logging.
func (c *Client) SetVerbose(v bool) {
	c.verbose = v
}

// SetAPIURL overrides the base URL (for --api-url flag).
func (c *Client) SetAPIURL(url string) {
	c.baseURL = strings.TrimRight(url, "/")
}

// SetToken overrides the bearer token.
func (c *Client) SetToken(token string) {
	c.token = token
}

func (c *Client) url(path string) string {
	return c.baseURL + apiPrefix + path
}

// doRequest executes an HTTP request with auth headers and returns the response body.
func (c *Client) doRequest(method, path string, body []byte, useScanner bool) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, c.url(path), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-Client", "cli")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Set auth header
	if useScanner {
		if c.scannerKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.scannerKey)
		}
	} else {
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
	}

	if c.verbose {
		fmt.Printf("→ %s %s\n", method, req.URL.String())
		if c.token != "" && !useScanner {
			fmt.Printf("→ Authorization: Bearer %s***\n", c.token[:min(8, len(c.token))])
		}
	}

	start := time.Now()
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &NetworkError{URL: c.baseURL, Err: err}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if c.verbose {
		fmt.Printf("← %d %s (%dms)\n", resp.StatusCode, resp.Status, time.Since(start).Milliseconds())
	}

	if resp.StatusCode >= 400 {
		return nil, parseAPIError(resp.StatusCode, respBody)
	}

	return respBody, nil
}

// Get performs an authenticated GET request.
func (c *Client) Get(path string) ([]byte, error) {
	return c.doRequest("GET", path, nil, false)
}

// Post performs an authenticated POST request with JSON body.
func (c *Client) Post(path string, body []byte) ([]byte, error) {
	return c.doRequest("POST", path, body, false)
}

// Patch performs an authenticated PATCH request with JSON body.
func (c *Client) Patch(path string, body []byte) ([]byte, error) {
	return c.doRequest("PATCH", path, body, false)
}

// PostPublic performs an unauthenticated POST request.
func (c *Client) PostPublic(path string, body []byte) ([]byte, error) {
	// Temporarily clear token
	origToken := c.token
	c.token = ""
	defer func() { c.token = origToken }()
	return c.doRequest("POST", path, body, false)
}

// GetScanner performs a GET request using the scanner API key.
func (c *Client) GetScanner(path string) ([]byte, error) {
	return c.doRequest("GET", path, nil, true)
}

// PostScanner performs a POST request using the scanner API key.
func (c *Client) PostScanner(path string, body []byte) ([]byte, error) {
	return c.doRequest("POST", path, body, true)
}
