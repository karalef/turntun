package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func ListenSig(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-signalChan
		log.Printf("Terminating...\n")
		cancel()
		<-signalChan
		log.Fatalf("Force exit...\n")
	}()

	return ctx, cancel
}
