package ipc

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func serve(t *testing.T) string {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "s.sock")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	go Serve(ctx, sock, log, func(context.Context, Request) Response { return Response{OK: true} })
	for i := 0; i < 100; i++ {
		if _, err := os.Stat(sock); err == nil {
			return sock
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("socket never appeared")
	return ""
}

func TestServeRejectsOversizedRequest(t *testing.T) {
	c, err := net.Dial("unix", serve(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	// No newline: an unbounded reader would buffer this forever.
	go c.Write(bytes.Repeat([]byte("x"), maxRequestBytes+1))
	line, _ := bufio.NewReader(c).ReadString('\n')
	if !strings.Contains(line, "bad request") {
		t.Fatalf("got %q, want a bad-request error", line)
	}
}

func TestHandleConnDropsSilentClient(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	done := make(chan struct{})
	go func() {
		handleConn(context.Background(), server, nil, nil, 50*time.Millisecond)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handleConn still waiting on a client that never sent a request")
	}
}
