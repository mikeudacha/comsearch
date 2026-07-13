package xkcd

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"comsearch/update/core"
)

const (
	lastPath   = "/info.0.json"
	maxRetries = 3
)

type comicResponse struct {
	Num        int    `json:"num"`
	Img        string `json:"img"`
	Title      string `json:"title"`
	SafeTitle  string `json:"safe_title"`
	Alt        string `json:"alt"`
	Transcript string `json:"transcript"`
}

type Client struct {
	log    *slog.Logger
	client http.Client
	url    string
}

func NewClient(url string, timeout time.Duration, log *slog.Logger) (*Client, error) {
	if url == "" {
		return nil, fmt.Errorf("empty base url specified")
	}
	return &Client{
		client: http.Client{Timeout: timeout},
		log:    log,
		url:    url,
	}, nil
}

func (c Client) Get(ctx context.Context, id int) (core.XKCDInfo, error) {
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		info, err := c.doGet(ctx, id)
		if err == nil {
			return info, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return core.XKCDInfo{}, ctx.Err()
		}
		c.log.Debug("retrying xkcd request", "comic_id", id, "attempt", attempt+1, "error", err)
		time.Sleep(time.Duration(attempt+1) * time.Second)
	}
	return core.XKCDInfo{}, lastErr
}

func (c Client) doGet(ctx context.Context, id int) (core.XKCDInfo, error) {
	url := fmt.Sprintf("%s/%d/info.0.json", c.url, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return core.XKCDInfo{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return core.XKCDInfo{}, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.log.Error("failed to close response body", "comic_id", id, "error", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return core.XKCDInfo{}, fmt.Errorf("xkcd returned status %d for comic %d", resp.StatusCode, id)
	}

	var comic comicResponse
	if err := json.NewDecoder(resp.Body).Decode(&comic); err != nil {
		return core.XKCDInfo{}, err
	}

	description := comic.Title + " " + comic.SafeTitle + " " + comic.Alt + " " + comic.Transcript

	return core.XKCDInfo{
		ID:          comic.Num,
		URL:         comic.Img,
		Description: description,
	}, nil
}

func (c Client) LastID(ctx context.Context) (int, error) {
	url := c.url + lastPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.log.Error("failed to close response body", "request", "last_id", "error", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("xkcd returned status %d", resp.StatusCode)
	}

	var comic comicResponse
	if err := json.NewDecoder(resp.Body).Decode(&comic); err != nil {
		return 0, err
	}

	return comic.Num, nil
}
