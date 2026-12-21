package comdirect

import (
	"context"
	"errors"
	"net/url"
	"time"
)

const (
	HttpRequestInfoHeaderKey        = "X-Http-Request-Info"
	OnceAuthenticationInfoHeaderKey = "X-Once-Authentication-Info"
	OnceAuthenticationHeaderKey     = "X-Once-Authentication"
	AuthorizationHeaderKey          = "Authorization"
	ContentTypeHeaderKey            = "Content-Type"
	AcceptHeaderKey                 = "Accept"

	Host           = "api.comdirect.de"
	ApiPath        = "/api"
	OAuthTokenPath = "/oauth/token"

	PasswordGrantType     = "password"
	SecondaryGrantType    = "cd_secondary"
	RefreshTokenGrantType = "refresh_token"

	DefaultHttpTimeout = time.Second * 30
	HttpsScheme        = "https"
	BearerPrefix       = "Bearer "

	PagingFirstQueryKey          = "paging-first"
	PagingCountQueryKey          = "paging-count"
	ProductTypeQueryKey          = "productType"
	TargetClientIDQueryKey       = "targetClientId"
	WithoutAttrQueryKey          = "without-attr"
	WithAttrQueryKey             = "with-attr"
	ClientConnectionTypeQueryKey = "clientConnectionType"
	OrderStatusQueryKey          = "orderStatus"
	VenueIDQueryKey              = "venueId"
	SideQueryKey                 = "side"
	OrderTypeQueryKey            = "orderType"
	InstrumentIDQueryKey         = "instrumentId"
	WKNQueryKey                  = "wkn"
	ISINQueryKey                 = "isin"
	TypeQueryKey                 = "type"
	BookingStatusQueryKey        = "bookingStatus"
	MaxBookingDateQueryKey       = "max-bookingDate"
	MinBookingDateQueryKey       = "min-bookingDate"
	TransactionStateQueryKey     = "transactionState"
	TransactionDirectionQueryKey = "transactionDirection"
	CustodyTypeQueryKey          = "custodyType"
	CountryQueryKey              = "country"
)

type Client struct {
	authenticator  *Authenticator
	http           *HTTPClient
	authentication *Authentication
}

type AmountValue struct {
	Value string `json:"value"`
	Unit  string `json:"unit"`
}

type Paging struct {
	Index   int `json:"index"`
	Matches int `json:"matches"`
}

// Options holds the query parameters of a request. The zero value is ready to use.
// A key may hold multiple values, which are sent as repeated query parameters
// (e.g. with-attr=a&with-attr=b).
type Options struct {
	values url.Values
}

// NewOptions returns new, empty Options.
func NewOptions() *Options {
	return &Options{}
}

// Add appends the value to the values of key.
func (o *Options) Add(key string, value string) *Options {
	if o.values == nil {
		o.values = url.Values{}
	}
	o.values.Add(key, value)
	return o
}

// Set replaces all values of key with the given value.
func (o *Options) Set(key string, value string) *Options {
	if o.values == nil {
		o.values = url.Values{}
	}
	o.values.Set(key, value)
	return o
}

// Del removes all values of key.
func (o *Options) Del(key string) *Options {
	o.values.Del(key)
	return o
}

// Get returns the first value of key or an empty string.
func (o *Options) Get(key string) string {
	return o.values.Get(key)
}

// Values returns a copy of all query parameters.
func (o *Options) Values() url.Values {
	values := url.Values{}
	for k, v := range o.values {
		values[k] = append([]string(nil), v...)
	}
	return values
}

// NewWithAuthenticator creates a new Client with a given Authenticator
func NewWithAuthenticator(authenticator *Authenticator) *Client {
	h := newHTTPClient()
	if authenticator != nil && authenticator.http != nil {
		// Share the HTTP client so that both respect the same rate limit.
		h = authenticator.http
	}
	return &Client{
		authenticator: authenticator,
		http:          h,
	}
}

// NewWithAuthOptions creates a new Client with given AuthOptions
func NewWithAuthOptions(options *AuthOptions) *Client {
	return NewWithAuthenticator(NewAuthenticator(options))
}

func NewWithAuthentication(authentication *Authentication) *Client {
	return &Client{
		authentication: authentication,
		http:           newHTTPClient(),
	}
}

// Authenticate uses the underlying Authenticator to authenticate against the comdirect REST API.
func (c *Client) Authenticate(ctx context.Context) (*Authentication, error) {
	if c.authenticator == nil {
		return nil, errors.New("authenticator cannot be nil")
	}
	authentication, err := c.authenticator.Authenticate(ctx)
	if err != nil {
		return nil, err
	}
	c.authentication = authentication
	return c.authentication, nil
}

func (c *Client) SetAuthentication(auth *Authentication) error {
	if auth == nil {
		return errors.New("authentication cannot be nil")
	}
	c.authentication = auth
	return nil
}

func (c *Client) GetAuthentication() *Authentication {
	return c.authentication
}

func (c *Client) IsAuthenticated() bool {
	return c.authentication != nil && c.authentication.accessToken.AccessToken != "" && !c.authentication.IsExpired()
}

// Revoke uses the underlying Authenticator to revoke an access token.
func (c *Client) Revoke(ctx context.Context) error {
	if c.authenticator == nil {
		return errors.New("authenticator cannot be nil")
	}
	if c.authentication == nil {
		return ErrNotAuthenticated
	}
	err := c.authenticator.Revoke(ctx, *c.authentication)
	if err != nil {
		return err
	}
	c.authentication = nil
	return nil
}

// Refresh uses the underlying Authenticator to refresh an access token.
func (c *Client) Refresh(ctx context.Context) (*Authentication, error) {
	if c.authenticator == nil {
		return nil, errors.New("authenticator cannot be nil")
	}
	if c.authentication == nil {
		return nil, ErrNotAuthenticated
	}
	authentication, err := c.authenticator.Refresh(ctx, *c.authentication)
	if err != nil {
		return nil, err
	}
	c.authentication = &authentication
	return c.authentication, nil
}
