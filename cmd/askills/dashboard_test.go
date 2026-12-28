package main

import (
	"net"
	"testing"
)

func TestListenWithDriftUsesNextFreePort(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupy port: %v", err)
	}
	port := occupied.Addr().(*net.TCPAddr).Port
	defer func() { _ = occupied.Close() }()

	listener, got, drifted, err := listenWithDrift("127.0.0.1", port, 5)
	if err != nil {
		t.Fatalf("listenWithDrift: %v", err)
	}
	defer func() { _ = listener.Close() }()

	if !drifted {
		t.Error("expected a drifted port")
	}
	if got <= port || got > port+5 {
		t.Errorf("got port %d, want within (%d, %d]", got, port, port+5)
	}
}

func TestListenWithDriftStrictFails(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupy port: %v", err)
	}
	port := occupied.Addr().(*net.TCPAddr).Port
	defer func() { _ = occupied.Close() }()

	if _, _, _, err := listenWithDrift("127.0.0.1", port, 0); err == nil {
		t.Fatal("expected an error when drifting is disabled")
	}
}

func TestListenWithDriftRejectsInvalidPort(t *testing.T) {
	if _, _, _, err := listenWithDrift("127.0.0.1", 0, 3); err == nil {
		t.Fatal("expected an error for port 0")
	}
	if _, _, _, err := listenWithDrift("127.0.0.1", 70000, 3); err == nil {
		t.Fatal("expected an error for an out-of-range port")
	}
}

func TestDisplayHost(t *testing.T) {
	cases := map[string]string{
		"":          "127.0.0.1",
		"0.0.0.0":   "127.0.0.1",
		"::":        "127.0.0.1",
		"::1":       "::1",
		"localhost": "localhost",
	}
	for host, want := range cases {
		if got := displayHost(host); got != want {
			t.Errorf("displayHost(%q) = %q, want %q", host, got, want)
		}
	}
}

func TestIsLoopbackHost(t *testing.T) {
	cases := map[string]bool{
		"":            true,
		"localhost":   true,
		"127.0.0.1":   true,
		"::1":         true,
		"0.0.0.0":     false,
		"192.168.1.5": false,
	}
	for host, want := range cases {
		if got := isLoopbackHost(host); got != want {
			t.Errorf("isLoopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}
