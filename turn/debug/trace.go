package debug

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
)

type traceCtxKey struct{}

func WithTrace(ctx context.Context, trace *Trace) context.Context {
	return context.WithValue(ctx, traceCtxKey{}, trace)
}

func TraceFromContext(ctx context.Context) *Trace {
	return ctx.Value(traceCtxKey{}).(*Trace)
}

func NewTrace(path string) *Trace {
	return &Trace{
		path: path,
	}
}

type Trace struct {
	path string
	idx  int
}

func (t *Trace) next(typ string) (io.WriteCloser, error) {
	name := filepath.Join(t.path, strconv.Itoa(t.idx)+"-"+typ+".txt")
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0655)
	if err != nil {
		return nil, err
	}
	t.idx++
	return f, nil
}

func (t *Trace) Request(url string, data url.Values, body io.Reader, dst any) error {
	all, err := io.ReadAll(body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(all, dst)
	if err != nil {
		return err
	}

	buf := bytes.NewBuffer(nil)
	err = json.Indent(buf, all, "", "  ")
	if err != nil {
		return err
	}

	tr, err := t.next("http")
	if err != nil {
		return err
	}
	defer tr.Close()

	fmt.Fprintln(tr, url+"\n")

	for k, v := range data {
		fmt.Fprintf(tr, "%s: %s\n", k, v[0])
	}
	if len(data) > 0 {
		fmt.Fprintln(tr)
	}

	_, err = buf.WriteTo(tr)
	return err
}

func (t *Trace) WSWrite(data any) error {
	if t == nil {
		return nil
	}
	tr, err := t.next("ws_write")
	if err != nil {
		return err
	}
	defer tr.Close()

	enc := json.NewEncoder(tr)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func (t *Trace) WSRead(msg []byte) error {
	if t == nil {
		return nil
	}

	buf := bytes.NewBuffer(nil)
	err := json.Indent(buf, msg, "", "  ")
	if err != nil {
		return err
	}

	tr, err := t.next("ws_read")
	if err != nil {
		return err
	}
	defer tr.Close()

	_, err = buf.WriteTo(tr)
	return err
}
