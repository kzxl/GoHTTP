package gohttp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Request represents an HTTP request being built.
type Request struct {
	client     *Client
	method     string
	url        string
	headers    http.Header
	queries    url.Values
	body       io.Reader
	ctx        context.Context
}

// newRequest creates a new Request.
func newRequest(c *Client, method, rawURL string) *Request {
	return &Request{
		client:  c,
		method:  method,
		url:     rawURL,
		headers: make(http.Header),
		queries: make(url.Values),
		ctx:     context.Background(),
	}
}

// Header sets a request header.
func (r *Request) Header(key, value string) *Request {
	r.headers.Set(key, value)
	return r
}

// Headers sets multiple request headers.
func (r *Request) Headers(headers map[string]string) *Request {
	for k, v := range headers {
		r.headers.Set(k, v)
	}
	return r
}

// BearerToken sets the Authorization header with a Bearer token.
func (r *Request) BearerToken(token string) *Request {
	r.headers.Set("Authorization", "Bearer "+token)
	return r
}

// BasicAuth sets the Authorization header with Basic auth.
func (r *Request) BasicAuth(username, password string) *Request {
	r.headers.Set("Authorization", "Basic "+basicAuth(username, password))
	return r
}

// Query adds a query parameter.
func (r *Request) Query(key, value string) *Request {
	r.queries.Add(key, value)
	return r
}

// Queries adds multiple query parameters.
func (r *Request) Queries(params map[string]string) *Request {
	for k, v := range params {
		r.queries.Add(k, v)
	}
	return r
}

// Body sets the request body from a reader.
func (r *Request) Body(reader io.Reader) *Request {
	r.body = reader
	return r
}

// BodyString sets the request body from a string.
func (r *Request) BodyString(s string) *Request {
	r.body = strings.NewReader(s)
	return r
}

// BodyJSON sets the request body as JSON and sets Content-Type.
func (r *Request) BodyJSON(v any) *Request {
	data, err := json.Marshal(v)
	if err != nil {
		// Store error, will be returned on Do()
		r.body = errReader{err: fmt.Errorf("marshaling JSON body: %w", err)}
		return r
	}
	r.body = bytes.NewReader(data)
	if r.headers.Get("Content-Type") == "" {
		r.headers.Set("Content-Type", "application/json")
	}
	return r
}

// BodyForm sets the request body as URL-encoded form data.
func (r *Request) BodyForm(data map[string]string) *Request {
	form := url.Values{}
	for k, v := range data {
		form.Set(k, v)
	}
	r.body = strings.NewReader(form.Encode())
	if r.headers.Get("Content-Type") == "" {
		r.headers.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return r
}

// WithContext sets the context for the request.
func (r *Request) WithContext(ctx context.Context) *Request {
	r.ctx = ctx
	return r
}

// Do executes the request and returns the response.
func (r *Request) Do() (*Response, error) {
	// Build URL with query params
	reqURL := r.url
	if len(r.queries) > 0 {
		if strings.Contains(reqURL, "?") {
			reqURL += "&" + r.queries.Encode()
		} else {
			reqURL += "?" + r.queries.Encode()
		}
	}

	// Create the HTTP request
	req, err := http.NewRequestWithContext(r.ctx, r.method, reqURL, r.body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Set headers (client defaults first, then request-specific)
	for k, vals := range r.client.headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}
	for k, vals := range r.headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}

	// Apply middleware chain
	handler := r.client.transport()
	for i := len(r.client.middlewares) - 1; i >= 0; i-- {
		handler = r.client.middlewares[i](handler)
	}

	// Execute with retry if configured
	var resp *http.Response
	if r.client.retryConfig != nil {
		resp, err = executeWithRetry(r.client.retryConfig, func() (*http.Response, error) {
			return handler(req)
		})
	} else {
		resp, err = handler(req)
	}

	if err != nil {
		return nil, err
	}

	return newResponse(resp)
}

// errReader is an io.Reader that always returns an error.
type errReader struct {
	err error
}

func (e errReader) Read([]byte) (int, error) {
	return 0, e.err
}

// basicAuth encodes username:password for Basic auth.
func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64Encode([]byte(auth))
}

func base64Encode(data []byte) string {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var buf strings.Builder
	buf.Grow((len(data)*4 + 2) / 3)

	for i := 0; i < len(data); i += 3 {
		var b0, b1, b2 byte
		b0 = data[i]
		if i+1 < len(data) {
			b1 = data[i+1]
		}
		if i+2 < len(data) {
			b2 = data[i+2]
		}

		buf.WriteByte(alphabet[b0>>2])
		buf.WriteByte(alphabet[((b0&0x03)<<4)|(b1>>4)])

		if i+1 < len(data) {
			buf.WriteByte(alphabet[((b1&0x0F)<<2)|(b2>>6)])
		} else {
			buf.WriteByte('=')
		}

		if i+2 < len(data) {
			buf.WriteByte(alphabet[b2&0x3F])
		} else {
			buf.WriteByte('=')
		}
	}

	return buf.String()
}
