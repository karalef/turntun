package config

import (
	"errors"

	"github.com/karalef/turntun/turn"
	"github.com/karalef/turntun/turn/telemost"
	"github.com/karalef/turntun/turn/vk"
)

type Client struct {
	// Listen is the address to listen on.
	Listen string `json:"listen"`

	// Forward is the address to forward to.
	Forward ResolvedUDPAddr `json:"forward"`

	// TURN overrides TURN server addr.
	TURN string `json:"turn"`

	// VK calls invite link https://vk.com/call/join/...
	VK string `json:"vk"`

	// Yandex telemost invite link https://telemost.yandex.ru/j/...
	Telemost string `json:"telemost"`
}

func (c Client) Validate() error {
	if c.Forward.UDPAddr == nil {
		return errors.New("forwarding address is required")
	}

	if (c.VK == "") == (c.Telemost == "") {
		return errors.New("either vk or telemost invite link is required")
	}

	return nil
}

func (c Client) Provider() turn.Provider {
	if c.VK != "" {
		return vk.New(c.VK)
	} else if c.Telemost != "" {
		return telemost.New(c.Telemost)
	} else {
		panic("config was not validated")
	}
}
