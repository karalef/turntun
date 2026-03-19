package main

import (
	"context"
	"flag"
	"io"
	"log"
	"net"
	"sync"

	"github.com/karalef/turntun/cmd"
	"github.com/karalef/turntun/config"
	"github.com/karalef/turntun/proxy"
	"github.com/karalef/turntun/proxy/smux"
	"github.com/karalef/turntun/proxy/tcp"
	"github.com/xtaci/kcp-go/v5"
)

var cfg *config.Server

func init() {
	configPath := flag.String("config", "", "config file path")
	flag.Parse()

	var err error
	cfg, err = config.Load[config.Server](*configPath)
	if err != nil {
		log.Fatal(err)
	}

	if err = cfg.Validate(); err != nil {
		log.Fatal(err)
	}
}

func main() {
	ctx, cancel := cmd.ListenSig(context.Background())
	defer cancel()

	sock, err := net.ListenUDP("udp", cfg.Listen.UDPAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer sock.Close()

	ln, err := kcp.ServeConn(nil, 10, 3, sock)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	in := proxy.Inbound[io.ReadWriteCloser]{
		Tag:     "smux",
		Session: smux.New(nil),
	}
	out := proxy.Outbound[string]{
		Tag:     "tcp",
		Session: tcp.Dialer{},
	}
	tun, err := proxy.Create(in, out, proxy.NewBuffer(0))
	if err != nil {
		log.Panic(err) // should never happen
	}

	err = serve(ctx, tun, ln)
	if err != nil {
		log.Println(err)
	}
}

func serve(ctx context.Context, tun *proxy.Tunnel[io.ReadWriteCloser, string], ln *kcp.Listener) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	stop := context.AfterFunc(ctx, func() {
		_ = ln.Close()
	})
	defer stop()

	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		conn, err := ln.Accept()
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		default:
			if err != nil {
				return err
			}
		}

		log.Printf("tunnel accepted  |  SMUX %s  =>  TCP %s", cfg.Listen.String(), cfg.Forward)
		wg.Go(func() {
			defer conn.Close()
			err := tun.Run(ctx, conn, cfg.Forward)
			if err != nil {
				cancel(err)
			}
		})
	}
}
