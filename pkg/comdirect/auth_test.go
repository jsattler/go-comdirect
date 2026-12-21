package comdirect

import (
	"strings"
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
	if strings.Trim(requestID, "0123456789") != "" {
		t.Errorf("request ID contains non-digit characters: %q", requestID)
	}
}

func TestGenerateRequestId_Unique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		seen[generateRequestID()] = true
	}
	// Collisions among 100 random 9-digit numbers are very unlikely; a few would still be fine.
	if len(seen) < 95 {
		t.Errorf("expected request IDs to be unique, got %d distinct out of 100", len(seen))
	}
}
