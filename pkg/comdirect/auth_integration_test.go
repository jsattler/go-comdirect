//go:build integration

package comdirect

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestAuthenticator_Authenticate_Live(t *testing.T) {
	authenticator := AuthenticatorFromEnv()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := authenticator.Authenticate(ctx)
	if err != nil {
		t.Errorf("authentication failed %s", err)
	}
}

func AuthenticatorFromEnv() *Authenticator {
	options := &AuthOptions{
		Username:     os.Getenv("COMDIRECT_USERNAME"),
		Password:     os.Getenv("COMDIRECT_PASSWORD"),
		ClientId:     os.Getenv("COMDIRECT_CLIENT_ID"),
		ClientSecret: os.Getenv("COMDIRECT_CLIENT_SECRET"),
	}
	return NewAuthenticator(options)
}
