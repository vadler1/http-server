package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

const (
	testTokenSecret   = "test-secret"
	testInvalidSecret = "invalid-secret"
	testUserID        = "00000000-0000-0000-0000-000000000000"
)

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.MustParse(testUserID)
	signed_token, err := MakeJWT(userID, testTokenSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	parsedUserID, err := ValidateJWT(signed_token, testTokenSecret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	if parsedUserID != userID {
		t.Fatalf("expected userID %v, got %v", userID, parsedUserID)
	}
}

func TestSecretMismatch(t *testing.T) {
	userID := uuid.MustParse(testUserID)
	signed_token, err := MakeJWT(userID, testTokenSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(signed_token, testInvalidSecret)
	if err == nil {
		t.Fatalf("expected error due to secret mismatch, got nil")
	}
}

func TestExpiredToken(t *testing.T) {
	userID := uuid.MustParse(testUserID)
	signed_token, err := MakeJWT(userID, testTokenSecret, -time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	_, err = ValidateJWT(signed_token, testTokenSecret)
	if err == nil {
		t.Fatalf("expected error due to expired token, got nil")
	}
}

func TestGetBearerToken(t *testing.T) {
	headers := make(http.Header)
	headers.Set("Authorization", "Bearer test-token")

	token, err := GetBearerToken(headers)
	if err != nil {
		t.Fatalf("GetBearerToken failed: %v", err)
	}
	if token != "test-token" {
		t.Fatalf("expected token 'test-token', got %v", token)
	}
}

func TestGetBearerTokenMissingHeader(t *testing.T) {
	headers := make(http.Header)

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatalf("expected error due to missing authorization header, got nil")
	}
}

func TestGetBearerTokenInvalidHeader(t *testing.T) {
	headers := make(http.Header)
	headers.Set("Authorization", "Invalid test-token")

	_, err := GetBearerToken(headers)
	if err == nil {
		t.Fatalf("expected error due to invalid authorization header, got nil")
	}
}
