package proxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// serveOn starts a server on one loopback address only, as Foundry on Windows
// may listen on ::1 alone.
func serveOn(t *testing.T, host string) int {
	t.Helper()
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Skipf("no %s loopback here: %v", host, err)
	}
	server := &http.Server{
		Handler:           http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "foundry") }),
		ReadHeaderTimeout: time.Second,
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	return listener.Addr().(*net.TCPAddr).Port
}

func TestProxyReachesAServerOnEitherLoopback(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "::1"} {
		t.Run(host, func(t *testing.T) {
			p, err := Start(serveOn(t, host), Options{Window: time.Minute})
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()

			resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", p.Port()))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != http.StatusOK || string(body) != "foundry" {
				t.Fatalf("got %d %q, want 200 \"foundry\"", resp.StatusCode, body)
			}
		})
	}
}

func TestDialLoopbackFailsWhenNothingListens(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if conn, err := DialLoopback(ctx, port); err == nil {
		_ = conn.Close()
		t.Fatal("dialed a port nothing listens on")
	}
}

// A Windows port forward can hold 127.0.0.1 on Foundry's port, accept every
// connection and never answer, while Foundry answers on ::1. Every request
// through the proxy must still reach Foundry.
func TestProxySkipsALoopbackThatNeverAnswers(t *testing.T) {
	port := serveOn(t, "::1")
	silent, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", fmt.Sprint(port)))
	if err != nil {
		t.Skipf("can't share the port on 127.0.0.1: %v", err)
	}
	t.Cleanup(func() { _ = silent.Close() })
	go func() {
		for {
			conn, err := silent.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { _ = conn.Close() })
		}
	}()

	p, err := Start(port, Options{Window: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	for i := range 20 {
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/", p.Port()))
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || string(body) != "foundry" {
			t.Fatalf("request %d: got %d %q", i, resp.StatusCode, body)
		}
	}
}

// Foundry can be slow to answer while it loads a world. Looking again for the
// right loopback must not hold up the players' new connections.
func TestRecheckDoesNotDelayNewConnections(t *testing.T) {
	release := make(chan struct{})
	asked := make(chan struct{}, 4)
	port := startOrigin(t, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		asked <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer close(release)

	u := &upstream{port: port, host: "127.0.0.1", checked: time.Now().Add(-2 * upstreamRecheck)}
	dialed := make(chan error, 1)
	go func() {
		conn, err := u.dial(context.Background(), "", "")
		if err == nil {
			_ = conn.Close()
		}
		dialed <- err
	}()

	select {
	case err := <-dialed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("the dial waited for the recheck")
	}
	select {
	case <-asked:
	case <-time.After(time.Second):
		t.Fatal("no recheck was made")
	}
}

func TestRecheckMovesToTheLoopbackThatAnswers(t *testing.T) {
	u := &upstream{port: serveOn(t, "::1"), host: "127.0.0.1"}
	u.recheck()
	if u.host != "::1" {
		t.Fatalf("host = %q, want ::1", u.host)
	}
}

func TestRecheckKeepsTheLoopbackWhenNoneAnswers(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()

	u := &upstream{port: port, host: "127.0.0.1"}
	u.recheck()
	if u.host != "127.0.0.1" {
		t.Fatalf("host = %q, want it kept", u.host)
	}
}

// A player who leaves halfway through a download says nothing about Foundry:
// the next connection must not have to look for it again.
func TestAPlayerLeavingKeepsTheLoopback(t *testing.T) {
	var looks atomic.Int64
	started := make(chan struct{})
	port := startOrigin(t, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/status":
			looks.Add(1)
		case "/map.webp":
			close(started)
			<-r.Context().Done()
		}
	}))
	p, err := Start(port, Options{Window: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	ctx, leave := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/map.webp", p.Port()), nil)
	if err != nil {
		t.Fatal(err)
	}
	left := make(chan struct{})
	go func() {
		defer close(left)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
		}
	}()
	<-started
	leave()
	<-left
	time.Sleep(50 * time.Millisecond)

	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", p.Port()))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if n := looks.Load(); n != 1 {
		t.Fatalf("looked for Foundry %d times, want 1", n)
	}
}
