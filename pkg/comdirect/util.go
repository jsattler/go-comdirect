package comdirect

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"time"

	"github.com/jsattler/go-comdirect/internal/httpstatus"
	"github.com/jsattler/go-comdirect/internal/mediatype"
	"golang.org/x/time/rate"
)

// TODO: Think about where to put the stuff in here.
// TODO: Currently this is a pool for everything that does not fit somewhere else

// ErrNotAuthenticated is returned when a request needs an authentication that is missing or expired.
var ErrNotAuthenticated = errors.New("comdirect: authentication is expired or not initialized")

// maxErrorBodySize limits how much of an error response body is kept in a ResponseError.
const maxErrorBodySize = 4096

// ResponseError is returned when the comdirect REST API responds with a non-2xx status code.
type ResponseError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *ResponseError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("comdirect: unexpected response status %s", e.Status)
	}
	return fmt.Sprintf("comdirect: unexpected response status %s: %s", e.Status, e.Body)
}

type HTTPClient struct {
	http.Client
	*rate.Limiter
	// baseURL overrides the default https://api.comdirect.de base URL. Used in tests.
	baseURL *url.URL
}

func newHTTPClient() *HTTPClient {
	return &HTTPClient{
		Client:  http.Client{Timeout: DefaultHttpTimeout},
		Limiter: rate.NewLimiter(10, 10),
	}
}

// apiURL returns api.comdirect.de/api/{path}
func (h *HTTPClient) apiURL(path string) *url.URL {
	return h.url(ApiPath + path)
}

// url returns api.comdirect.de/{path}
func (h *HTTPClient) url(path string) *url.URL {
	if h.baseURL == nil {
		return &url.URL{Host: Host, Scheme: HttpsScheme, Path: path}
	}
	u := *h.baseURL
	u.Path = path
	return &u
}

func encodeOptions(url *url.URL, options []*Options) {
	if len(options) == 0 {
		return
	}
	q := url.Query()
	for _, o := range options {
		if o == nil {
			continue
		}
		for k, values := range o.values {
			for _, v := range values {
				q.Add(k, v)
			}
		}
	}
	url.RawQuery = q.Encode()
}

func generateSessionID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%032d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

// generateRequestID returns a random 9-digit request ID.
func generateRequestID() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000_000))
	if err != nil {
		return fmt.Sprintf("%09d", time.Now().UnixNano()%1_000_000_000)
	}
	return fmt.Sprintf("%09d", n.Int64())
}

// send waits for the rate limiter and sends the request without inspecting the response.
func (h *HTTPClient) send(request *http.Request) (*http.Response, error) {
	if err := h.Wait(request.Context()); err != nil {
		return nil, err
	}
	return h.Do(request)
}

// do sends the request and returns a *ResponseError if the response status is not 2xx.
// On success, the caller is responsible for closing the response body.
func (h *HTTPClient) do(request *http.Request) (*http.Response, error) {
	res, err := h.send(request)
	if err != nil {
		return nil, err
	}
	if !httpstatus.Is2xx(res) {
		defer res.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBodySize))
		return nil, &ResponseError{StatusCode: res.StatusCode, Status: res.Status, Body: string(body)}
	}
	return res, nil
}

// exchange sends the request and decodes the JSON response body into target.
// The returned response body is already closed.
func (h *HTTPClient) exchange(request *http.Request, target interface{}) (*http.Response, error) {
	res, err := h.do(request)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if err = json.NewDecoder(res.Body).Decode(target); err != nil {
		return res, fmt.Errorf("comdirect: failed to decode response: %w", err)
	}
	return res, nil
}

// get sends an authenticated GET request to api.comdirect.de/api/{path} and decodes the
// JSON response into target.
func (c *Client) get(ctx context.Context, path string, options []*Options, target interface{}) error {
	if !c.IsAuthenticated() {
		return ErrNotAuthenticated
	}
	info, err := requestInfoJSON(c.authentication.sessionID)
	if err != nil {
		return err
	}

	u := c.http.apiURL(path)
	encodeOptions(u, options)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header = defaultHeaders(c.authentication.accessToken.AccessToken, string(info))

	_, err = c.http.exchange(req, target)
	return err
}

func requestInfoJSON(sessionID string) ([]byte, error) {
	info := &requestInfo{ClientRequestID: clientRequestID{
		SessionID: sessionID,
		RequestID: generateRequestID(),
	}}
	return json.Marshal(info)
}

func defaultHeaders(accessToken string, requestInfoHeader string) http.Header {
	return http.Header{
		AcceptHeaderKey:          {mediatype.ApplicationJson},
		ContentTypeHeaderKey:     {mediatype.ApplicationJson},
		AuthorizationHeaderKey:   {BearerPrefix + accessToken},
		HttpRequestInfoHeaderKey: {requestInfoHeader},
	}
}
