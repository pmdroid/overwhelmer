package http

import (
	"bytes"
	"context"
	"fmt"
	"github.com/pmdroid/overwhelmer/pkg/core"
	"github.com/rs/zerolog/log"
	"io"
	"net/http"
	"time"
)

type Plugin struct {
	timeout    time.Duration
	httpClient *http.Client

	headers map[string]string
	uri     string
	method  string
}

func NewPlugin() *Plugin {
	return &Plugin{}
}

func (h *Plugin) Name() string {
	return "http"
}

func (h *Plugin) Description() string {
	return "A plugin for making HTTP requests"
}

func (h *Plugin) Configure(config map[string]interface{}) error {
	log.
		Trace().
		Interface("config", config).
		Msg("Configuring HTTP plugin")

	url, ok := config["uri"].(string)
	if !ok && url == "" {
		return fmt.Errorf("missing or empty URI")
	}

	h.uri = url

	method, ok := config["method"].(string)
	if !ok && method == "" {
		return fmt.Errorf("missing or empty method")
	}

	h.method = method

	if timeout, ok := config["timeout"].(string); ok {
		timeout, err := time.ParseDuration(timeout)
		if err != nil {
			return fmt.Errorf("invalid timeout format: %w", err)
		}

		h.timeout = timeout
	}

	if headers, ok := config["headers"].(map[string]interface{}); ok {
		h.headers = make(map[string]string)
		for key, value := range headers {
			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("invalid header value: %s", key)
			}

			h.headers[key] = str
		}
	}

	h.httpClient = &http.Client{
		Timeout: h.timeout,
	}

	log.
		Trace().
		Str("uri", h.uri).
		Dur("timeout", h.timeout).
		Interface("headers", h.headers).
		Msg("Configured HTTP plugin")

	return nil
}

func (h *Plugin) Execute(ctx context.Context, data []byte, workerID int) (*core.Result, error) {
	if h.httpClient == nil {
		log.
			Error().
			Msg("HTTP client not initialized")

		return nil, fmt.Errorf("HTTP client not initialized")
	}

	var bodyReader io.Reader
	if data != nil {
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(h.method, h.uri, bodyReader)
	if err != nil {
		log.
			Trace().
			Err(err).
			Msg("Error creating HTTP request")

		return nil, err
	}

	for header, value := range h.headers {
		req.Header.Set(header, value)
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		log.
			Trace().
			Err(err).
			Msg("Error making HTTP request")

		return &core.Result{
			Success:  false,
			Error:    err,
			WorkerID: workerID,
		}, nil
	}

	defer func() {
		if resp.Body != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}()

	success := resp.StatusCode >= 200 && resp.StatusCode < 400
	result := &core.Result{
		Success:  success,
		Error:    nil,
		WorkerID: workerID,
	}

	if !success {
		result.Error = fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	return result, nil
}

func (h *Plugin) Cleanup(ctx context.Context) error {
	log.
		Trace().
		Msg("Cleaning up HTTP plugin")

	if h.httpClient != nil && h.httpClient.Transport != nil {
		if transport, ok := h.httpClient.Transport.(*http.Transport); ok {
			transport.CloseIdleConnections()
		}
	}

	return nil
}

var _ core.LoadTester = &Plugin{}
