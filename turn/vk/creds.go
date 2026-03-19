package vk

import (
	"context"
	"encoding/json"

	"net/url"

	"github.com/google/uuid"
	"github.com/karalef/turntun/common"
	"github.com/karalef/turntun/turn"
)

type accessToken struct {
	AccessToken string `json:"access_token"`
	ExpiredAt   int    `json:"expired_at"`
}

type tokenPayload struct {
	Payload string `json:"payload"`
	UserID  int    `json:"user_id"`
}

type anonToken struct {
	Token      string `json:"token"`
	ApiBaseURL string `json:"api_base_url"`
}

type callsSessionKey struct {
	SessionKey       string `json:"session_key"`
	SessionSecretKey string `json:"session_secret_key"`
	ApiServer        string `json:"api_server"`
}

type callsTURNServer struct {
	Token      string `json:"token"`
	Endpoint   string `json:"endpoint"`
	WtEndpoint string `json:"wt_endpoint"`
	TURNServer struct {
		URLs       []string `json:"urls"`
		Username   string   `json:"username"`
		Credential string   `json:"credential"`
	} `json:"turn_server"`
	STUNServer struct {
		URLs []string `json:"urls"`
	} `json:"stun_server"`
	ClientType   string `json:"client_type"`
	DeviceIdx    int    `json:"device_idx"`
	ID           string `json:"id"`
	P2PForbidden bool   `json:"p2p_forbidden"`
}

func GetCreds(ctx context.Context, link string) (*turn.Creds, error) {
	const v = "5.264"
	const appID = "6287487"
	const okAppID = "CGMMEJLGDIHBABABA"
	const clientID = appID
	const clientSecret = "QbYic1K3lEV5kTGiqlq2"
	loginToken, err := loginMethod[accessToken](ctx, url.Values{
		"app_id":                  {appID},
		"client_id":               {clientID},
		"client_secret":           {clientSecret},
		"scopes":                  {"audio_anonymous,video_anonymous,photos_anonymous,profile_anonymous"},
		"isApiOauthAnonymEnabled": {"false"},
		"version":                 {"1"},
	})
	if err != nil {
		return nil, err
	}

	tokenPayload, err := vkMethod[tokenPayload](ctx,
		"calls.getAnonymousAccessTokenPayload",
		url.Values{
			"v":         {v},
			"client_id": {clientID},
		},
		url.Values{
			"access_token": {loginToken.AccessToken},
		})
	if err != nil {
		return nil, err
	}

	token, err := loginMethod[accessToken](ctx, url.Values{
		"app_id":        {appID},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"token_type":    {"messages"},
		"payload":       {tokenPayload.Payload},
		"version":       {"1"},
	})
	if err != nil {
		return nil, err
	}

	aToken, err := vkMethod[anonToken](ctx,
		"calls.getAnonymousToken",
		url.Values{
			"v": {v},
		}, url.Values{
			"vk_join_link": {"https://vk.com/call/join/" + link},
			"name":         {"ttun"},
			"access_token": {token.AccessToken},
		})
	if err != nil {
		return nil, err
	}

	sessionKey, err := okMethod[callsSessionKey](ctx, url.Values{
		"session_data": {string(common.Must(json.Marshal(map[string]any{
			"version":        2,
			"device_id":      uuid.New(),
			"client_version": "1.1",
			"client_type":    "SDK_JS",
		})))},
		"method":          {"auth.anonymLogin"},
		"format":          {"JSON"},
		"application_key": {okAppID},
	})
	if err != nil {
		return nil, err
	}

	server, err := okMethod[callsTURNServer](ctx, url.Values{
		"joinLink":        {link},
		"isVideo":         {"false"},
		"protocolVersion": {"5"},
		"anonymToken":     {aToken.Token},
		"method":          {"vchat.joinConversationByLink"},
		"format":          {"JSON"},
		"application_key": {okAppID},
		"session_key":     {sessionKey.SessionKey},
	})
	if err != nil {
		return nil, err
	}

	srv := server.TURNServer
	addr := turn.CleanAddr(srv.URLs[0])

	return &turn.Creds{
		Addr:       addr,
		STUN:       addr,
		Network:    "udp",
		Username:   srv.Username,
		Credential: srv.Credential,
	}, nil
}
