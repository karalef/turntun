package turn

import (
	"context"
	"strings"

	"github.com/karalef/turntun/common"
)

type Provider interface {
	GetCreds(context.Context) (*Creds, error)
}

func CleanAddr(addr string) string {
	addr = strings.Split(addr, "?")[0]
	addr = common.TrimPrefix(addr, "turn:", "turns:")
	return addr
}

func Provide(ctx context.Context, cfg Config, p Provider) (Config, error) {
	creds, err := p.GetCreds(ctx)
	if err != nil {
		return cfg, err
	}
	if cfg.Creds.Addr != "" {
		creds.Addr = cfg.Creds.Addr
	}
	cfg.Creds = *creds
	return cfg, nil
}
