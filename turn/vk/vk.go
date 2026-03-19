package vk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/karalef/turntun/turn/debug"
)

type apiResponse[T any] struct {
	Error    *apiError `json:"error"`
	Response T         `json:"response"`
}

type apiError struct {
	Code int    `json:"error_code"`
	Msg  string `json:"error_msg"`
}

func (e *apiError) Error() string { return fmt.Sprintf("(%d) %s", e.Code, e.Msg) }

func vkMethod[T any](ctx context.Context, method string, params, data url.Values) (*T, error) {
	url := "https://api.vk.ru/method/" + method
	resp, err := do[apiResponse[T]](ctx, url, params, data)
	if err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, resp.Error
	}
	return &resp.Response, nil
}

type loginResponse[T any] struct {
	Type string `json:"type"`
	Data T      `json:"data"`
}

func loginMethod[T any](ctx context.Context, data url.Values) (*T, error) {
	resp, err := do[loginResponse[T]](ctx, "https://login.vk.ru/?act=get_anonym_token", nil, data)
	if err != nil {
		return nil, err
	}
	if resp.Type != "okay" {
		return nil, fmt.Errorf("login error: %s", resp.Type)
	}
	return &resp.Data, nil
}

func okMethod[T any](ctx context.Context, data url.Values) (*T, error) {
	return do[T](ctx, "https://calls.okcdn.ru/fb.do", nil, data)
}

func do[T any](ctx context.Context, url string, params, data url.Values) (*T, error) {
	defer client.CloseIdleConnections()

	if params != nil {
		url = url + "?" + params.Encode()
	}
	var body io.Reader
	if data != nil {
		body = strings.NewReader(data.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Add("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:144.0) Gecko/20100101 Firefox/144.0")
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status=%s body=%s", resp.Status, string(body))
	}

	var res T
	if trace := debug.TraceFromContext(ctx); trace != nil {
		return &res, trace.Request(url, data, resp.Body, &res)
	}

	return &res, json.NewDecoder(resp.Body).Decode(&res)
}

var client = &http.Client{
	Timeout: 20 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	},
}
