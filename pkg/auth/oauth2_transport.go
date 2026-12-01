package auth

import (
	"net/http"
)

// OAuth2Transport is an http.RoundTripper that attaches a bearer token
// from an OAuth2TokenSource to outgoing requests and retries once with a
// freshly minted token when the server answers 401 — the case where a
// cached token the client still considers live has been revoked or
// expired server-side. Tokens the client itself sees as expired never
// reach the wire: the source re-mints before sending.
//
// A request that already carries an Authorization header is passed
// through untouched, keeping the documented precedence that an explicit
// header (e.g. -H on the request command) wins over a stored credential.
type OAuth2Transport struct {
	// Base performs the underlying round trip; nil means
	// http.DefaultTransport.
	Base http.RoundTripper

	// Source supplies (and re-mints) tokens.
	Source *OAuth2TokenSource
}

// RoundTrip implements http.RoundTripper.
func (t *OAuth2Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}

	if req.Header.Get("Authorization") == "" {
		token, err := t.Source.Token()
		if err != nil {
			return nil, err
		}
		req = cloneRequestWithAuth(req, bearerValue(token))
	}

	resp, err := base.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	// 401: the token is dead as far as the server is concerned. Drop the
	// cached token, mint a fresh one and retry exactly once; if the fresh
	// token is also rejected the 401 is returned as-is.
	if resp.StatusCode == http.StatusUnauthorized {
		t.Source.Invalidate()
		token, mintErr := t.Source.Token()
		if mintErr != nil {
			return resp, nil
		}
		retryReq, canResend := retryableRequest(req, bearerValue(token))
		if !canResend {
			return resp, nil
		}

		// Drain and close the 401 body so the underlying connection can
		// be reused for the retry.
		drainAndClose(resp)

		retried, retryErr := base.RoundTrip(retryReq)
		if retryErr != nil {
			return nil, retryErr
		}
		return retried, nil
	}
	return resp, nil
}

// bearerValue formats a token as the Authorization header value, defaulting
// the scheme to Bearer when the server did not name one.
func bearerValue(token *Token) string {
	scheme := token.TokenType
	if scheme == "" {
		scheme = "Bearer"
	}
	return scheme + " " + token.AccessToken
}

// http3Capable mirrors pkg/client's exported HTTP3Capable interface
// (interface{ SupportsHTTP3() bool }) structurally — OAuth2Transport wraps
// transports that may be HTTP/3-capable, and a client gate on that
// interface must see through the wrapper without pkg/auth importing
// pkg/client.
type http3Capable interface {
	SupportsHTTP3() bool
}

// SupportsHTTP3 reports whether the wrapped base transport can attempt
// HTTP/3, so a transport chain that recognizes HTTP3Capable wrappers
// treats OAuth2Transport exactly like the transport it wraps.
func (t *OAuth2Transport) SupportsHTTP3() bool {
	if t == nil {
		return false
	}
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	capable, ok := base.(http3Capable)
	return ok && capable.SupportsHTTP3()
}

// cloneRequestWithAuth returns a copy of req with Authorization set to
// value. The original body reader cannot be reused after the first send;
// retryableRequest handles that concern for the retry path.
func cloneRequestWithAuth(req *http.Request, value string) *http.Request {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", value)
	return clone
}

// retryableRequest prepares req for a second send with a new Authorization
// value. A body-bearing request is only retryable when GetBody can replay
// it (http.NewRequest installs GetBody for buffered bodies); a consumed,
// unreplayable body would send empty content on the retry, so those are
// reported as not retryable and the original 401 is returned.
func retryableRequest(req *http.Request, authValue string) (*http.Request, bool) {
	if req.Body != nil && req.Body != http.NoBody && req.GetBody == nil {
		return nil, false
	}
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", authValue)
	if clone.GetBody != nil {
		body, err := clone.GetBody()
		if err != nil {
			return nil, false
		}
		clone.Body = body
	}
	return clone, true
}

// drainAndClose discards the remainder of a response body and closes it.
func drainAndClose(resp *http.Response) {
	const drainLimit = 4096
	buf := make([]byte, drainLimit)
	_, _ = resp.Body.Read(buf)
	_ = resp.Body.Close()
}
