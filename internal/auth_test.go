package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

const secret = "secret"

func TestCreateToken(t *testing.T) {
	userID := uuid.New()
	expiresIn := 1 * time.Hour

	_, err := MakeJWT(userID, secret, expiresIn)

	if err != nil {
		t.Error("Failed to create token: ", err)
	}
}

func TestValidateToken(t *testing.T) {
	userID := uuid.New()
	expiresIn := 1 * time.Hour

	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Error("Failed to create token: ", err)
	}

	actualID, err := ValidateJWT(token, secret)

	if err != nil {
		t.Error("Failed to validate token:", err)
	}

	if actualID != userID {
		t.Errorf("Tests expects ID %v but got %v", userID, actualID)
	}
}

func TestBadSecret(t *testing.T) {
	userID := uuid.New()
	expiresIn := 1 * time.Hour

	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Error("Failed to create token: ", err)
	}

	_, err = ValidateJWT(token, "badSecret")

	if err == nil {
		t.Error("Expected ValidateJWT to return an error")
	}
}

func TestExpiredToken(t *testing.T) {
	userID := uuid.New()
	expiresIn := -1 * time.Hour

	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Error("Failed to create token: ", err)
	}

	_, err = ValidateJWT(token, "badSecret")

	if err == nil {
		t.Error("Expected ValidateJWT to return an error")
	}
}
