package main

import (
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestRelayGPGClientDisconnect(t *testing.T) {
	conn, agent := net.Pipe()
	defer conn.Close()
	defer agent.Close()

	// The client has disconnected, but the agent is still waiting for commands.
	done := make(chan struct{})
	go func() {
		relayGPG(conn, strings.NewReader(""), io.Discard)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("relay still waiting for agent after client EOF")
	}
}
