package comdirect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jsattler/go-comdirect/internal/mediatype"
)

// Authenticator is responsible for authenticating against the comdirect REST API.
// It uses the given AuthOptions for authentication and returns an AccessToken in case
// the authentication flow was successful. Authenticator is using golang's default http.Client.
type Authenticator struct {
	authOptions *AuthOptions
	http        *httpClient
}

// authContext encapsulates the state that is passed through the comdirect authentication flow.
type authContext struct {
	accessToken  AccessToken
	requestInfo  requestInfo
	session      session
	onceAuthInfo onceAuthenticationInfo
}

// Authentication represents an authentication object for the comdirect REST API.
type Authentication struct {
	accessToken AccessToken
	sessionID   string
	time        time.Time
}

// AuthOptions encapsulates the information for authentication against the comdirect REST API.
type AuthOptions struct {
	Username     string
	Password     string
	ClientId     string
	ClientSecret string
}

// AccessToken represents an OAuth2 token that is returned from the comdirect REST API.
type AccessToken struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	CustomerID   string `json:"kdnr"`
	BPID         int    `json:"bpid"`
	ContactID    int    `json:"kontaktId"`
}

// requestInfo represents an x-http-request-info header exchanged with the comdirect REST API.
type requestInfo struct {
	ClientRequestID clientRequestID `json:"clientRequestId"`
}

// clientRequestID represents a client request ID that is exchanged with the comdirect REST API.
type clientRequestID struct {
	SessionID string `json:"sessionId"`
	RequestID string `json:"requestId"`
}

// session represents a TAN session that is exchanged with the comdirect REST API.
type session struct {
	Identifier       string `json:"identifier"`
	SessionTanActive bool   `json:"sessionTanActive"`
	Activated2FA     bool   `json:"activated2FA"`
}

// onceAuthenticationInfo represents the x-once-authentication-info header exchanged with
// the comdirect REST API.
type onceAuthenticationInfo struct {
	Id             string   `json:"id"`
	Typ            string   `json:"typ"`
	AvailableTypes []string `json:"availableTypes"`
	Link           link     `json:"link"`
}

type link struct {
	Href   string `json:"href"`
	Rel    string `json:"rel"`
	Method string `json:"method"`
}

type authStatus struct {
	AuthenticationId string `json:"authenticationId"`
	Status           string `json:"status"`
}

// authStatusPollInterval is how often the status of a pending login is checked.
var authStatusPollInterval = 3 * time.Second

// NewAuthenticator creates a new Authenticator by passing AuthOptions
// and an http.Client with a timeout of DefaultHttpTimeout.
func NewAuthenticator(options *AuthOptions) *Authenticator {
	return &Authenticator{
		authOptions: options,
		http:        newHTTPClient(),
	}
}

func NewAuthentication(accessToken AccessToken, sessionID string, time time.Time) *Authentication {
	return &Authentication{
		accessToken: accessToken,
		sessionID:   sessionID,
		time:        time,
	}
}

func (a *Authentication) AccessToken() AccessToken {
	return a.accessToken
}

func (a *Authentication) SessionID() string {
	return a.sessionID
}

// LoginTime returns the time at which the access token was issued or last refreshed.
func (a *Authentication) LoginTime() time.Time {
	return a.time
}

// ExpiresAt returns the time at which the access token expires.
func (a *Authentication) ExpiresAt() time.Time {
	return a.time.Add(time.Duration(a.accessToken.ExpiresIn) * time.Second)
}

// Authenticate authenticates against the comdirect REST API.
func (a *Authenticator) Authenticate(ctx context.Context) (*Authentication, error) {

	authCtx, err := a.passwordGrant(ctx, a.authOptions)
	if err != nil {
		return nil, err
	}

	authCtx, err = a.fetchSessionStatus(ctx, authCtx)
	if err != nil {
		return nil, err
	}

	authCtx, err = a.validateSessionTan(ctx, authCtx)
	if err != nil {
		return nil, err
	}

	authCtx, err = a.checkAuthenticationStatus(ctx, authCtx)
	if err != nil {
		return nil, err
	}

	authCtx, err = a.activateSessionTan(ctx, authCtx)
	if err != nil {
		return nil, err
	}

	authCtx, err = a.secondaryFlow(ctx, authCtx)
	if err != nil {
		return nil, err
	}

	return &Authentication{
		accessToken: authCtx.accessToken,
		sessionID:   authCtx.requestInfo.ClientRequestID.SessionID,
		time:        time.Now(),
	}, err
}

func (a *Authenticator) Refresh(ctx context.Context, auth Authentication) (Authentication, error) {
	encoded := url.Values{
		"grant_type":    {refreshTokenGrantType},
		"client_id":     {a.authOptions.ClientId},
		"client_secret": {a.authOptions.ClientSecret},
		"refresh_token": {auth.accessToken.RefreshToken},
	}.Encode()

	body := io.NopCloser(strings.NewReader(encoded))
	req := &http.Request{
		Method: http.MethodPost,
		URL:    a.http.url(oauthTokenPath),
		Header: http.Header{
			http.CanonicalHeaderKey(acceptHeaderKey):      {mediatype.ApplicationJson},
			http.CanonicalHeaderKey(contentTypeHeaderKey): {mediatype.XWWWFormUrlEncoded},
		},
		Body: body,
	}
	req = req.WithContext(ctx)

	var accessToken AccessToken
	if _, err := a.http.exchange(req, &accessToken); err != nil {
		return auth, err
	}

	auth.accessToken = accessToken
	auth.time = time.Now()
	return auth, nil
}

func (a *Authenticator) Revoke(ctx context.Context, auth Authentication) error {

	req := &http.Request{
		Method: http.MethodDelete,
		URL:    a.http.url(oauthRevokePath),
		Header: http.Header{
			http.CanonicalHeaderKey(acceptHeaderKey):        {mediatype.ApplicationJson},
			http.CanonicalHeaderKey(contentTypeHeaderKey):   {mediatype.XWWWFormUrlEncoded},
			http.CanonicalHeaderKey(authorizationHeaderKey): {bearerPrefix + auth.accessToken.AccessToken},
		},
	}
	req = req.WithContext(ctx)
	response, err := a.http.do(req)
	if err != nil {
		return fmt.Errorf("could not revoke access token: %w", err)
	}
	return response.Body.Close()
}

func (a *Authentication) IsExpired() bool {
	return a.ExpiresAt().Before(time.Now())
}

// Step 2.1
func (a *Authenticator) passwordGrant(ctx context.Context, options *AuthOptions) (authContext, error) {

	urlEncoded := url.Values{
		"username":      {options.Username},
		"password":      {options.Password},
		"grant_type":    {passwordGrantType},
		"client_id":     {options.ClientId},
		"client_secret": {options.ClientSecret},
	}.Encode()

	body := io.NopCloser(strings.NewReader(urlEncoded))
	req := &http.Request{
		Method: http.MethodPost,
		URL:    a.http.url(oauthTokenPath),
		Header: http.Header{
			http.CanonicalHeaderKey(acceptHeaderKey):      {mediatype.ApplicationJson},
			http.CanonicalHeaderKey(contentTypeHeaderKey): {mediatype.XWWWFormUrlEncoded},
		},
		Body: body,
	}
	req = req.WithContext(ctx)

	authCtx := authContext{
		accessToken: AccessToken{},
	}
	_, err := a.http.exchange(req, &authCtx.accessToken)

	return authCtx, err
}

// Step 2.2
func (a *Authenticator) fetchSessionStatus(ctx context.Context, authCtx authContext) (authContext, error) {
	authCtx.requestInfo = requestInfo{
		ClientRequestID: clientRequestID{
			SessionID: generateSessionID(),
			RequestID: generateRequestID(),
		},
	}
	requestInfoJSON, err := json.Marshal(authCtx.requestInfo)
	if err != nil {
		return authCtx, err
	}

	req := &http.Request{
		Method: http.MethodGet,
		URL:    a.http.url("/api/session/clients/user/v1/sessions"),
		Header: http.Header{
			authorizationHeaderKey:   {bearerPrefix + authCtx.accessToken.AccessToken},
			acceptHeaderKey:          {mediatype.ApplicationJson},
			contentTypeHeaderKey:     {mediatype.ApplicationJson},
			httpRequestInfoHeaderKey: {string(requestInfoJSON)},
		},
	}
	req = req.WithContext(ctx)

	var sessions []session
	if _, err = a.http.exchange(req, &sessions); err != nil {
		return authCtx, err
	}

	if len(sessions) == 0 {
		return authCtx, errors.New("length of returned session array is zero; expected at least one")
	}

	authCtx.session = sessions[0]

	return authCtx, err
}

// Step: 2.3
func (a *Authenticator) validateSessionTan(ctx context.Context, authCtx authContext) (authContext, error) {
	authCtx.session.SessionTanActive = true
	authCtx.session.Activated2FA = true
	jsonSession, err := json.Marshal(authCtx.session)
	if err != nil {
		return authCtx, err
	}

	authCtx.requestInfo.ClientRequestID.RequestID = generateRequestID()
	JSONRequestInfo, err := json.Marshal(authCtx.requestInfo)
	if err != nil {
		return authCtx, err
	}

	path := fmt.Sprintf("/api/session/clients/user/v1/sessions/%s/validate", authCtx.session.Identifier)
	body := io.NopCloser(strings.NewReader(string(jsonSession)))
	req := &http.Request{
		Method: http.MethodPost,
		URL:    a.http.url(path),
		Header: http.Header{
			authorizationHeaderKey:   {bearerPrefix + authCtx.accessToken.AccessToken},
			acceptHeaderKey:          {mediatype.ApplicationJson},
			contentTypeHeaderKey:     {mediatype.ApplicationJson},
			httpRequestInfoHeaderKey: {string(JSONRequestInfo)},
		},
		Body: body,
	}
	req = req.WithContext(ctx)

	res, err := a.http.exchange(req, &authCtx.session)
	if err != nil || res == nil {
		return authCtx, err
	}

	jsonOnceAuthInfo := res.Header.Get(onceAuthenticationInfoHeaderKey)
	if jsonOnceAuthInfo == "" {
		return authCtx, errors.New("x-once-authentication-info header missing in response")
	}

	err = json.Unmarshal([]byte(jsonOnceAuthInfo), &authCtx.onceAuthInfo)
	return authCtx, err
}

// Step 2.4
func (a *Authenticator) activateSessionTan(ctx context.Context, authCtx authContext) (authContext, error) {
	authCtx.requestInfo.ClientRequestID.RequestID = generateRequestID()
	requestInfoJSON, err := json.Marshal(authCtx.requestInfo)
	if err != nil {
		return authCtx, err
	}

	onceAuthInfoHeader := fmt.Sprintf(`{"id":"%s"}`, authCtx.onceAuthInfo.Id)
	path := fmt.Sprintf("/api/session/clients/user/v1/sessions/%s", authCtx.session.Identifier)
	JSONSession, err := json.Marshal(authCtx.session)

	if err != nil {
		return authContext{}, err
	}

	req := &http.Request{
		Method: http.MethodPatch,
		URL:    a.http.url(path),
		Header: http.Header{
			authorizationHeaderKey:          {bearerPrefix + authCtx.accessToken.AccessToken},
			acceptHeaderKey:                 {mediatype.ApplicationJson},
			contentTypeHeaderKey:            {mediatype.ApplicationJson},
			httpRequestInfoHeaderKey:        {string(requestInfoJSON)},
			onceAuthenticationInfoHeaderKey: {onceAuthInfoHeader},
		},
		Body: io.NopCloser(strings.NewReader(string(JSONSession))),
	}
	req = req.WithContext(ctx)

	_, err = a.http.exchange(req, &authCtx.session)

	if err != nil {
		return authCtx, err
	}

	return authCtx, nil
}

// Step 2.5
func (a *Authenticator) secondaryFlow(ctx context.Context, authCtx authContext) (authContext, error) {

	body := url.Values{
		"token":         {authCtx.accessToken.AccessToken},
		"grant_type":    {secondaryGrantType},
		"client_id":     {a.authOptions.ClientId},
		"client_secret": {a.authOptions.ClientSecret},
	}.Encode()

	req := &http.Request{
		Method: http.MethodPost,
		URL:    a.http.url(oauthTokenPath),
		Header: http.Header{
			http.CanonicalHeaderKey(acceptHeaderKey):      {mediatype.ApplicationJson},
			http.CanonicalHeaderKey(contentTypeHeaderKey): {mediatype.XWWWFormUrlEncoded},
		},
		Body: io.NopCloser(strings.NewReader(body)),
	}
	req = req.WithContext(ctx)

	_, err := a.http.exchange(req, &authCtx.accessToken)
	return authCtx, err
}

func (a *Authenticator) checkAuthenticationStatus(ctx context.Context, authCtx authContext) (authContext, error) {
	authCtx.requestInfo.ClientRequestID.RequestID = generateRequestID()
	requestInfoJson, err := json.Marshal(authCtx.requestInfo)
	if err != nil {
		return authCtx, err
	}

	req := &http.Request{
		Method: http.MethodGet,
		URL:    a.http.url(authCtx.onceAuthInfo.Link.Href),
		Header: http.Header{
			authorizationHeaderKey:   {bearerPrefix + authCtx.accessToken.AccessToken},
			acceptHeaderKey:          {mediatype.ApplicationJson},
			contentTypeHeaderKey:     {mediatype.ApplicationJson},
			httpRequestInfoHeaderKey: {string(requestInfoJson)},
		},
	}
	req = req.WithContext(ctx)

	for {
		select {
		case <-time.After(authStatusPollInterval):
			response, err := a.http.do(req)
			if err != nil {
				return authCtx, fmt.Errorf("failed to check authentication status: %w", err)
			}
			var authStatus authStatus
			err = json.NewDecoder(response.Body).Decode(&authStatus)
			_ = response.Body.Close()
			if err != nil {
				return authCtx, err
			}

			if authStatus.Status == "AUTHENTICATED" {
				return authCtx, nil
			}
		// When timeout is reached return with error
		case <-ctx.Done():
			return authCtx, ctx.Err()
		}
	}

}
