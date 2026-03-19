package main

import (
	"context"
	"flag"
	"io"
	"log"

	"github.com/karalef/turntun/cmd"
	"github.com/karalef/turntun/config"
	"github.com/karalef/turntun/proxy"
	"github.com/karalef/turntun/proxy/smux"
	"github.com/karalef/turntun/proxy/tcp"
	"github.com/karalef/turntun/turn"
	"github.com/xtaci/kcp-go/v5"
)

var cfg *config.Client

func init() {
	configPath := flag.String("config", "", "config file path")
	flag.Parse()

	var err error
	cfg, err = config.Load[config.Client](*configPath)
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

	turnConf := turn.Config{
		Creds: turn.Creds{
			Addr: cfg.TURN,
		},
		IPv6: cfg.Forward.IsV6(),
	}
	var err error
	turnConf, err = turn.Provide(ctx, turnConf, cfg.Provider())
	if err != nil {
		log.Fatal(err)
	}

	socket, err := turn.New(turnConf).Listen(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer socket.Close()

	conn, err := kcp.NewConn2(cfg.Forward.UDPAddr, nil, 10, 3, socket)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	in := proxy.Inbound[string]{
		Tag:     "tcp",
		Session: tcp.Server{},
	}
	out := proxy.Outbound[io.ReadWriteCloser]{
		Tag:     "smux",
		Session: smux.Mux{},
	}

	tun, err := proxy.Create(in, out, proxy.NewBuffer(0))
	if err != nil {
		log.Panic(err) // should never happen
	}
	tun.OnAcceptError = func(err error) error {
		log.Printf("accept error: %v", err)
		return nil
	}
	tun.OnRelayError = func(err error) error { log.Println(err); return nil }

	log.Printf("tunnel created  |  TCP %s  =>  SMUX %s", cfg.Listen, cfg.Forward.String())

	err = tun.Run(ctx, cfg.Listen, conn)
	if err != nil {
		log.Fatal(err)
	}
}
