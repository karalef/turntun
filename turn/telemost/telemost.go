package telemost

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/karalef/turntun/turn/debug"
)

var httpClient = &http.Client{
	Timeout: 20 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	},
}

type ConferenceResponse struct {
	URI                 string `json:"uri"`
	RoomID              string `json:"room_id"`
	PeerID              string `json:"peer_id"`
	ClientConfiguration struct {
		MediaServerURL string `json:"media_server_url"`
	} `json:"client_configuration"`
	Credentials string `json:"credentials"`
}

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:144.0) Gecko/20100101 Firefox/144.0"
const telemostURL = "https://telemost.yandex.ru/"

func getConference(ctx context.Context, link string) (*ConferenceResponse, error) {
	endpoint := "https://cloud-api.yandex.ru/telemost_front/v2/telemost/conferences/" +
		url.PathEscape(telemostURL+"j/"+link) +
		"/connection?next_gen_media_platform_allowed=false"

	defer httpClient.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", telemostURL)
	req.Header.Set("Origin", telemostURL)
	req.Header.Set("Client-Instance-Id", uuid.New().String())

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GetConference: status=%s body=%s", resp.Status, string(body))
	}

	var result ConferenceResponse
	if trace := debug.TraceFromContext(ctx); trace != nil {
		return &result, trace.Request(endpoint, nil, resp.Body, &result)
	}

	return &result, json.NewDecoder(resp.Body).Decode(&result)
}

func wsDial(ctx context.Context, mediaServerURL string) (*websocket.Conn, error) {
	h := http.Header{}
	h.Set("Origin", telemostURL)
	h.Set("User-Agent", userAgent)

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	dialer := websocket.Dialer{}
	conn, _, err := dialer.DialContext(ctx, mediaServerURL, h)
	if err != nil {
		return nil, fmt.Errorf("ws dial: %w", err)
	}

	return conn, nil
}
