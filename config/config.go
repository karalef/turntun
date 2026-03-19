package config

import (
	"encoding/json"
	"net"
	"os"
)

func Load[T interface{ Client | Server }](path string) (*T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	var cfg T
	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

type ResolvedUDPAddr struct {
	*net.UDPAddr
}

func (r *ResolvedUDPAddr) IsV6() bool {
	return r.UDPAddr.IP.To4() == nil
}

func (r *ResolvedUDPAddr) UnmarshalJSON(b []byte) error {
	a, err := net.ResolveUDPAddr("udp", string(b[1:len(b)-1]))
	if err != nil {
		return err
	}
	r.UDPAddr = a
	return nil
}
