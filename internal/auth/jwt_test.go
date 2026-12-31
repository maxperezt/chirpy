package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeJWT(t *testing.T) {
	const tokenSecret = "superSecret"

	type params struct {
		tokenString string
		tokenSecret string
	}

	testUserID, _ := uuid.Parse("425d625d-62a4-40c9-a07a-83ae133fb4ee")
	expiresIn, _ := time.ParseDuration("1m")
	tokenString, _ := MakeJWT(testUserID, tokenSecret, expiresIn)

	expiresInPast, _ := time.ParseDuration("-1ns")
	tokenExpired, _ := MakeJWT(testUserID, tokenSecret, expiresInPast)

	cases := []struct {
		name     string
		input    params
		expected uuid.UUID
		wantErr  bool
	}{
		{
			name: "valid-token",
			input: params{
				tokenString: tokenString,
				tokenSecret: tokenSecret,
			},
			expected: testUserID,
			wantErr:  false,
		},
		{
			name: "invalid-secret",
			input: params{
				tokenString: tokenString,
				tokenSecret: "invalid",
			},
			expected: uuid.UUID{},
			wantErr:  true,
		},
		{
			name: "expired-token",
			input: params{
				tokenString: tokenExpired,
				tokenSecret: tokenSecret,
			},
			expected: uuid.UUID{},
			wantErr:  true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			userID, err := ValidateJWT(c.input.tokenString, c.input.tokenSecret)
			if (err != nil) != c.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v", err, c.wantErr)
			}
			if !c.wantErr && userID != c.expected {
				t.Errorf("ValidateJWT() expects %v, got %v", c.expected, userID)
			}
		})
	}
}
