package smux

import (
	"context"
	"io"
	"strconv"

	"github.com/karalef/turntun/proxy"
	"github.com/xtaci/smux"
)

var _ proxy.Dialer[io.ReadWriteCloser] = (*Mux)(nil)
var _ proxy.Server[io.ReadWriteCloser] = (*Mux)(nil)

func New(config *smux.Config) Mux {
	return Mux{config}
}

type Mux struct {
	Config *smux.Config
}

func (m Mux) Dial(ctx context.Context, conn io.ReadWriteCloser) (proxy.Opener, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sess, err := smux.Client(conn, m.Config)
	if err != nil {
		return nil, err
	}

	return (*Session)(sess), nil
}

func (m Mux) Serve(conn io.ReadWriteCloser) (proxy.Listener, error) {
	sess, err := smux.Server(conn, m.Config)
	if err != nil {
		return nil, err
	}
	return (*Session)(sess), nil
}

var _ proxy.Listener = (*Session)(nil)
var _ proxy.Opener = (*Session)(nil)

type Session smux.Session

func (c *Session) Close() error { return (*smux.Session)(c).Close() }

func (c *Session) Open(ctx context.Context) (proxy.Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	str, err := (*smux.Session)(c).OpenStream()
	if err != nil {
		return nil, err
	}
	return smuxStream{str}, nil
}

func (c *Session) Accept() (proxy.Stream, error) {
	str, err := (*smux.Session)(c).AcceptStream()
	if err != nil {
		return nil, err
	}
	return smuxStream{str}, nil
}

type smuxStream struct{ *smux.Stream }

func (s smuxStream) ID() string {
	return strconv.FormatUint(uint64(s.Stream.ID()), 16)
}
