package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

type Inbound[T any] struct {
	Tag     string
	Session Server[T]
}

type Outbound[T any] struct {
	Tag     string
	Session Dialer[T]
}

// OnErrorFunc is a function which calls on error occurred.
// If it returns an error, the process will stop.
type OnErrorFunc func(error) error

func Create[I, O any](in Inbound[I], out Outbound[O], buf *Buffer) (*Tunnel[I, O], error) {
	if buf == nil || in.Session == nil || out.Session == nil {
		return nil, errors.New("proxy: bad tunnel config")
	}

	return &Tunnel[I, O]{
		in:  in,
		out: out,
		buf: buf,
	}, nil
}

type Tunnel[I, O any] struct {
	in  Inbound[I]
	out Outbound[O]
	buf *Buffer

	OnAcceptError OnErrorFunc
	OnRelayError  OnErrorFunc
}

func event(err error, f OnErrorFunc) error {
	if err == nil || f == nil {
		return nil
	}
	return f(err)
}

// Run starts the tunnel.
// It can be called multiple times.
func (t *Tunnel[I, O]) Run(ctx context.Context, source I, target O) error {
	ln, err := t.in.Session.Serve(source)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	context.AfterFunc(ctx, func() {
		// Prevent Accept from blocking when
		// there are no new connections.
		ln.Close()
	})

	cl, err := t.out.Session.Dial(ctx, target)
	if err != nil {
		return err
	}
	defer cl.Close()

	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		lstr, err := ln.Accept()
		if err != nil {
			if err = event(err, t.OnAcceptError); err != nil {
				return err
			}
			continue
		}

		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		default:
		}

		wg.Go(func() {
			err := t.handle(ctx, lstr, cl)
			if err = event(err, t.OnRelayError); err != nil {
				cancel(err)
			}
		})
	}
}

func (t *Tunnel[_, _]) handle(ctx context.Context, lstr Stream, client Opener) error {
	defer lstr.Close()

	rstr, err := client.Open(ctx)
	if err != nil {
		return fmt.Errorf("open stream failed: %w", err)
	}
	defer rstr.Close()

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	stop := context.AfterFunc(ctx, func() {
		now := time.Now()
		lstr.SetDeadline(now)
		rstr.SetDeadline(now)
	})
	defer stop()

	var wg sync.WaitGroup
	wg.Go(func() {
		cancel(t.relay(rstr, t.out.Tag, lstr, t.in.Tag))
	})
	wg.Go(func() {
		cancel(t.relay(lstr, t.in.Tag, rstr, t.out.Tag))
	})
	wg.Wait()

	return context.Cause(ctx)
}

func (t *Tunnel[_, _]) relay(dst io.Writer, to string, src io.Reader, from string) error {
	err := t.buf.Copy(dst, src)
	if err != nil {
		return fmt.Errorf("[%s] -> [%s] relay failed: %v", from, to, err)
	}
	return nil
}
