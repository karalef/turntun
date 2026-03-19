package telemost

import (
	"context"
	"strings"

	"github.com/karalef/turntun/turn"
)

func New(joinLink string) Provider {
	_, id, _ := strings.Cut(joinLink, "j/")
	if idx := strings.IndexAny(id, "/?#"); idx != -1 {
		id = id[:idx]
	}
	return Provider(id)
}

var _ turn.Provider = (*Provider)(nil)

type Provider string

func (p Provider) GetCreds(ctx context.Context) (*turn.Creds, error) {
	return GetCreds(ctx, string(p))
}
