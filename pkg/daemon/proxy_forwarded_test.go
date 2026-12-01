package daemon

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// X-Forwarded-For probe and contract tests (QA-MUSTER-054): an echo backend
// records the exact X-Forwarded-For header set it receives from requests
// proxied by a production NewProxyHandler, once over a real unix socket and
// once over TCP. The daemon must never emit the unix pseudo-host "@", and a
// client-supplied X-Forwarded-For must never pass through unaltered.

// xffEchoBackend returns an httptest server that pushes the
// X-Forwarded-For header value slice it received onto the returned channel
// (one entry per request; senders run sequentially in these tests).
func xffEchoBackend(t *testing.T) (*httptest.Server, chan []string) {
	t.Helper()
	seen := make(chan []string, 8)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- append([]string(nil), r.Header.Values("X-Forwarded-For")...)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(backend.Close)
	return backend, seen
}

// serveProxyOnUnix serves handler on a real unix-domain socket and returns
// the socket path. The socket lives in its own short temp directory:
// sun_path is capped at 108 bytes, and t.TempDir() derives its name from the
// (sub)test name, which overflows that cap and makes bind fail with
// "invalid argument".
func serveProxyOnUnix(t *testing.T, handler http.Handler) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "xff-probe")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s.sock")
	l, err := net.Listen("unix", sock)
	require.NoError(t, err)
	srv := &http.Server{Handler: handler}
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(func() { _ = srv.Close() })
	return sock
}

// unixClient returns an HTTP client that dials the unix socket regardless of
// the request URL host.
func unixClient(sock string) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", sock)
			},
		},
		Timeout: 5 * time.Second,
	}
}

// probeXFF sends one request through the given client and returns the
// X-Forwarded-For set the backend saw. baseURL is the real address for TCP
// clients (the unix client ignores the host via its DialContext).
func probeXFF(t *testing.T, client *http.Client, seen chan []string, baseURL, clientXFF string) []string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, baseURL+"/echo", nil)
	require.NoError(t, err)
	if clientXFF != "" {
		req.Header.Set("X-Forwarded-For", clientXFF)
	}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	select {
	case got := <-seen:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("echo backend never saw the proxied request")
		return nil
	}
}

// TestXFFProbe prints the received X-Forwarded-For header set for the four
// probe arms (unix-socket / TCP client × with / without a client-supplied
// XFF) against an echo backend. Evidence companion to TestProxyXForwardedFor;
// run with -v to quote the sets.
func TestXFFProbe(t *testing.T) {
	backend, seen := xffEchoBackend(t)
	handler := NewProxyHandler(backend.URL)

	// Arm A: unix-socket client (RemoteAddr is the "@" pseudo-host).
	sock := serveProxyOnUnix(t, handler)
	uc := unixClient(sock)
	unixURL := "http://unix-socket-daemon"
	t.Logf("PROBE arm=unix clientXFF=%q received X-Forwarded-For set: %#v", "", probeXFF(t, uc, seen, unixURL, ""))
	t.Logf("PROBE arm=unix clientXFF=%q received X-Forwarded-For set: %#v", "203.0.113.7", probeXFF(t, uc, seen, unixURL, "203.0.113.7"))

	// Arm B: TCP client.
	tcpSrv := httptest.NewServer(handler)
	t.Cleanup(tcpSrv.Close)
	tc := tcpSrv.Client()
	t.Logf("PROBE arm=tcp clientXFF=%q received X-Forwarded-For set: %#v", "", probeXFF(t, tc, seen, tcpSrv.URL, ""))
	t.Logf("PROBE arm=tcp clientXFF=%q received X-Forwarded-For set: %#v", "203.0.113.7", probeXFF(t, tc, seen, tcpSrv.URL, "203.0.113.7"))
}

// TestProxyXForwardedFor asserts the forwarded header set for both clients:
// unix-socket clients must yield no X-Forwarded-For at all (no "@" pseudo-
// host, no surviving client-supplied value), and TCP clients must yield
// exactly the daemon-observed address, appended to any client-supplied value
// so nothing passes through unaltered.
func TestProxyXForwardedFor(t *testing.T) {
	const clientXFF = "203.0.113.7"

	t.Run("unix_socket_client_no_header_without_client_xff", func(t *testing.T) {
		backend, seen := xffEchoBackend(t)
		handler := NewProxyHandler(backend.URL)
		sock := serveProxyOnUnix(t, handler)

		got := probeXFF(t, unixClient(sock), seen, "http://unix-socket-daemon", "")
		assert.Empty(t, got,
			"unix-socket client: no address exists to forward; backend must receive no X-Forwarded-For (got %#v)", got)
	})

	t.Run("unix_socket_client_client_supplied_xff_stripped", func(t *testing.T) {
		backend, seen := xffEchoBackend(t)
		handler := NewProxyHandler(backend.URL)
		sock := serveProxyOnUnix(t, handler)

		got := probeXFF(t, unixClient(sock), seen, "http://unix-socket-daemon", clientXFF)
		assert.Empty(t, got,
			"unix-socket client: a client-supplied X-Forwarded-For must be stripped, not left as the only vouched value (got %#v)", got)
	})

	t.Run("tcp_client_receives_only_daemon_observed_addr", func(t *testing.T) {
		backend, seen := xffEchoBackend(t)
		handler := NewProxyHandler(backend.URL)
		tcpSrv := httptest.NewServer(handler)
		t.Cleanup(tcpSrv.Close)

		got := probeXFF(t, tcpSrv.Client(), seen, tcpSrv.URL, "")
		require.Len(t, got, 1, "TCP client with no client-supplied XFF: exactly one element expected")
		assert.NotEqual(t, "@", got[0], "the unix pseudo-host must never be forwarded")
		assert.NotContains(t, got[0], "@")
		assert.Contains(t, got[0], ":", "expected the observed host:port, got %#v", got)
	})

	t.Run("tcp_client_client_supplied_xff_altered_not_passthrough", func(t *testing.T) {
		backend, seen := xffEchoBackend(t)
		handler := NewProxyHandler(backend.URL)
		tcpSrv := httptest.NewServer(handler)
		t.Cleanup(tcpSrv.Close)

		got := probeXFF(t, tcpSrv.Client(), seen, tcpSrv.URL, clientXFF)
		require.NotEmpty(t, got)
		assert.NotEqual(t, []string{clientXFF}, got,
			"a client-supplied X-Forwarded-For must not pass through unaltered (got %#v)", got)
		assert.Equal(t, clientXFF, got[0], "append semantics preserved: client claim first")
		last := got[len(got)-1]
		assert.Contains(t, last, ":", "last element must be the daemon-observed host:port, got %#v", got)
		assert.NotEqual(t, clientXFF, last)
	})
}

// TestProxyXForwardedForUnaddressableRemoteAddrStripped pins the strip rule
// for every non-address RemoteAddr shape the connection layer can report —
// the "@" unix pseudo-host, a named unix peer (socket path), and an empty
// peer — via direct handler invocation.
func TestProxyXForwardedForUnaddressableRemoteAddrStripped(t *testing.T) {
	backend, seen := xffEchoBackend(t)
	handler := NewProxyHandler(backend.URL)

	for _, remoteAddr := range []string{"@", "/run/openapi-cli-peer.sock", ""} {
		t.Run("remote_"+remoteAddr, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/echo", nil)
			req.RemoteAddr = remoteAddr
			req.Header.Set("X-Forwarded-For", "203.0.113.7")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)

			select {
			case got := <-seen:
				assert.Empty(t, got,
					"unaddressable RemoteAddr %q: client-supplied X-Forwarded-For must be stripped and nothing synthesized (got %#v)", remoteAddr, got)
				assert.NotContains(t, strings.Join(got, ","), "@")
			case <-time.After(5 * time.Second):
				t.Fatal("echo backend never saw the proxied request")
			}
		})
	}
}
