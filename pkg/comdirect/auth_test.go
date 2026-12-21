package comdirect

import (
	"testing"
)

func TestNewAuthenticator(t *testing.T) {
	options := &AuthOptions{
		Username:     "",
		Password:     "",
		ClientId:     "",
		ClientSecret: "",
	}
	authenticator := NewAuthenticator(options)
	if authenticator.authOptions != options {
		t.Errorf("actual AuthOptions differ from expected: %v", authenticator.authOptions)
	}
}

func TestGenerateSessionId(t *testing.T) {
	sessionID := generateSessionID()
	if len(sessionID) != 32 {
		t.Errorf("length of session id not equal to 32: %d", len(sessionID))
	}
}

func TestGenerateRequestId(t *testing.T) {
	requestID := generateRequestID()
	if len(requestID) != 9 {
		t.Errorf("length of request ID is not equal to 9: %d", len(requestID))
	}
}
