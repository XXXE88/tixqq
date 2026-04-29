package pkg

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

const BaseURL = "https://xti.qq.com/api/v3/ti"

type Client struct {
	AppKey   string
	HTTP     *http.Client
}

type APIResponse struct {
	Raw json.RawMessage
}

func (r *APIResponse) JSON(pretty bool) string {
	if pretty {
		var buf bytes.Buffer
		if err := json.Indent(&buf, r.Raw, "", "  "); err == nil {
			return buf.String()
		}
	}
	return string(r.Raw)
}

func NewClient(appkey string) *Client {
	return &Client{
		AppKey: appkey,
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Query(ctx context.Context, action string, params map[string]interface{}) (*APIResponse, error) {
	body := map[string]interface{}{
		"c_version": "3.0",
		"c_action":  action,
		"c_appkey":  c.AppKey,
	}
	for k, v := range params {
		body[k] = v
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return &APIResponse{Raw: json.RawMessage(respBody)}, nil
}

func (c *Client) Upload(ctx context.Context, action string, fields map[string]string, filePath string, queryParams map[string]string) (*APIResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	_ = writer.WriteField("c_version", "3.0")
	_ = writer.WriteField("c_action", action)
	_ = writer.WriteField("c_appkey", c.AppKey)

	for k, v := range fields {
		_ = writer.WriteField(k, v)
	}

	if filePath != "" {
		f, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("open file: %w", err)
		}
		defer f.Close()

		part, err := writer.CreateFormFile("file", filePath)
		if err != nil {
			return nil, fmt.Errorf("create form file: %w", err)
		}
		if _, err := io.Copy(part, f); err != nil {
			return nil, fmt.Errorf("write file: %w", err)
		}
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	url := BaseURL
	if len(queryParams) > 0 {
		parts := make([]string, 0, len(queryParams))
		for k, v := range queryParams {
			parts = append(parts, k+"="+v)
		}
		url += "?" + strings.Join(parts, "&")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return &APIResponse{Raw: json.RawMessage(respBody)}, nil
}
