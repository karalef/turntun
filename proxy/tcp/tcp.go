package tcp

import (
	"context"
	"net"

	"github.com/karalef/turntun/proxy"
)

var _ proxy.Dialer[string] = (*Dialer)(nil)

type Dialer struct {
	Dialer net.Dialer
}

func (c Dialer) New(addr string) Opener {
	return Opener{Dialer: c.Dialer, Addr: addr}
}

func (c Dialer) Dial(ctx context.Context, addr string) (proxy.Opener, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.New(addr), nil
}

var _ proxy.Server[string] = (*Server)(nil)

type Server struct{}

func (s Server) Serve(addr string) (proxy.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return Listener{ln}, nil
}

var _ proxy.Opener = (*Opener)(nil)

type Opener struct {
	Dialer net.Dialer
	Addr   string
}

func (o Opener) Open(ctx context.Context) (proxy.Stream, error) {
	conn, err := o.Dialer.DialContext(ctx, "tcp", o.Addr)
	if err != nil {
		return nil, err
	}
	return tcpStream{conn}, nil
}

func (_ Opener) Close() error { return nil }

var _ proxy.Listener = (*Listener)(nil)

type Listener struct{ net.Listener }

func (l Listener) Accept() (proxy.Stream, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return tcpStream{conn}, nil
}

type tcpStream struct{ net.Conn }

func (s tcpStream) ID() string { return s.RemoteAddr().String() }
