package turn

import (
	"fmt"
	"net"
	"os"
	"runtime"
	"sync"

	"github.com/pion/turn/v5"
)

type serverConn struct {
	client *turn.Client
	socket net.PacketConn
}

func (sc *serverConn) close() error {
	sc.client.Close()
	return sc.socket.Close()
}

type relay struct {
	net.PacketConn
	factory *Listener
	conn    *serverConn
	once    sync.Once
}

func (r *relay) WriteTo(p []byte, addr net.Addr) (n int, err error) {
	if _, ok := addr.(*net.UDPAddr); !ok {
		pcs := make([]uintptr, 32)
		runtime.Callers(1, pcs)
		frames := runtime.CallersFrames(pcs)
		fmt.Printf("called with no udp addr: [%s] %s\n", addr.Network(), addr.String())
		for {
			f, more := frames.Next()
			if !more {
				break
			}
			fmt.Printf("%s\n\t%s:%d\n", f.Function, f.File, f.Line)
		}
		os.Exit(1)
	}
	return r.PacketConn.WriteTo(p, addr)
}

func (r *relay) Close() error {
	var err error
	r.once.Do(func() {
		err = r.PacketConn.Close()
		r.factory.releaseConn(r.conn)
	})
	return err
}
