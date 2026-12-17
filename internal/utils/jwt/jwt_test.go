package utils

import (
	"testing"

	jwt "github.com/golang-jwt/jwt/v5"
)

func TestGenerateTokenIncludesLocationID(t *testing.T) {
	secretKey := []byte("test-secret")
	const userID = "5b49b9e2-4a90-4bc4-84da-59d88184606f"
	const locationID = "8388e908-8826-43c5-9638-e9a7a34f4d39"

	tokenString, _, err := GenerateToken(secretKey, userID, locationID)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	token, err := jwt.Parse(*tokenString, func(token *jwt.Token) (any, error) {
		return secretKey, nil
	})
	if err != nil {
		t.Fatalf("jwt.Parse() error = %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		t.Fatal("generated token has invalid claims")
	}
	if claims["user_id"] != userID {
		t.Errorf("user_id claim = %v, want %s", claims["user_id"], userID)
	}
	if claims["location_id"] != locationID {
		t.Errorf("location_id claim = %v, want %s", claims["location_id"], locationID)
	}
}
