package config

import "errors"

type Server struct {
	// Listen is the address to listen on.
	Listen ResolvedUDPAddr `json:"listen"`

	// Forward is the address to forward to.
	Forward string `json:"forward"`
}

func (s Server) Validate() error {
	if s.Forward == "" {
		return errors.New("forwarding address is required")
	}

	return nil
}
