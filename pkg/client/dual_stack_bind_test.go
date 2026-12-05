// Copyright 2025 The Muster Authors
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errForbiddenUDPPort mirrors the failure a windows-latest runner returns for a
// UDP bind inside its reserved ephemeral range (INT-CI-020):
//
//	listen udp 127.0.0.1:65337: bind: An attempt was made to access a socket in
//	a way forbidden by its access permissions
//
// It is a plain error here on purpose: the retry must not depend on matching a
// platform-specific errno, only on "this number was refused".
var errForbiddenUDPPort = errors.New("listen udp 127.0.0.1:65337: bind: " +
	"An attempt was made to access a socket in a way forbidden by its access permissions")

// closeTrackingListener records whether the fixture released the listener it
// drew for a refused attempt.
type closeTrackingListener struct {
	net.Listener
	closed bool
}

func (l *closeTrackingListener) Close() error {
	l.closed = true
	return l.Listener.Close()
}

// TestBindDualStackLoopback_RetriesPastForbiddenUDPPorts is the forced-loop
// simulation: the first three UDP binds are refused exactly as a reserved
// ephemeral range refuses them, and the binding must still resolve — on a fresh
// port, with each refused attempt's TCP listener released, and with both legs
// landing on the SAME port number.
func TestBindDualStackLoopback_RetriesPastForbiddenUDPPorts(t *testing.T) {
	const forbidden = 3

	var (
		attempts  int
		listeners []*closeTrackingListener
	)

	listenTCP := func() (net.Listener, error) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		tracked := &closeTrackingListener{Listener: ln}
		listeners = append(listeners, tracked)
		return tracked, nil
	}
	listenUDP := func(addr *net.UDPAddr) (*net.UDPConn, error) {
		attempts++
		if attempts <= forbidden {
			return nil, errForbiddenUDPPort
		}
		return net.ListenUDP("udp", addr)
	}

	bind, err := bindDualStackLoopback(dualStackBindAttempts, listenTCP, listenUDP)
	require.NoError(t, err, "a run of forbidden UDP ports must not fail the fixture")
	t.Cleanup(func() {
		_ = bind.pc.Close()
		_ = bind.ln.Close()
	})

	assert.Equal(t, forbidden+1, attempts, "the helper must retry once per refused port")
	require.Len(t, listeners, attempts)

	for i, l := range listeners[:forbidden] {
		assert.True(t, l.closed,
			"attempt %d's TCP listener must be released so the next attempt draws a different port", i+1)
	}
	assert.False(t, listeners[len(listeners)-1].closed,
		"the listener that was actually used must stay open")

	tcpAddr, ok := bind.ln.Addr().(*net.TCPAddr)
	require.True(t, ok, "the kept listener must be a TCP listener")
	udpAddr, ok := bind.pc.LocalAddr().(*net.UDPAddr)
	require.True(t, ok, "the kept socket must be a UDP socket")
	assert.Equal(t, tcpAddr.Port, udpAddr.Port,
		"both legs must share one port number (the QA-MUSTER-063 property)")
	assert.True(t, tcpAddr.IP.Equal(udpAddr.IP), "both legs must share one address")
}

// TestBindDualStackLoopback_ExhaustsAttempts proves the retry is BOUNDED and
// still reports the underlying refusal loudly instead of returning a nil pair.
func TestBindDualStackLoopback_ExhaustsAttempts(t *testing.T) {
	const attempts = 3

	var tried int
	listenUDP := func(*net.UDPAddr) (*net.UDPConn, error) {
		tried++
		return nil, errForbiddenUDPPort
	}

	bind, err := bindDualStackLoopback(attempts, netListenLoopbackTCP, listenUDP)
	require.Error(t, err, "an exhausted retry must be an error, never a silent nil binding")
	assert.Equal(t, attempts, tried, "the helper must stop at its attempt bound")
	assert.Nil(t, bind.ln, "a failed binding must not hand back a listener")
	assert.Nil(t, bind.pc, "a failed binding must not hand back a socket")
	assert.ErrorIs(t, err, errForbiddenUDPPort, "the last refusal must stay in the error chain")
	assert.Contains(t, err.Error(), "after 3 attempts", "the error must name the bound it exhausted")
}

// TestBindDualStackLoopback_BindsRealPair is the unforced control: on a host
// that allows the first UDP bind, the helper returns a live pair on one port.
func TestBindDualStackLoopback_BindsRealPair(t *testing.T) {
	bind, err := bindDualStackLoopback(dualStackBindAttempts, netListenLoopbackTCP, netListenLoopbackUDP)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = bind.pc.Close()
		_ = bind.ln.Close()
	})

	tcpAddr, ok := bind.ln.Addr().(*net.TCPAddr)
	require.True(t, ok)
	udpAddr, ok := bind.pc.LocalAddr().(*net.UDPAddr)
	require.True(t, ok)
	assert.Equal(t, tcpAddr.Port, udpAddr.Port)
}
