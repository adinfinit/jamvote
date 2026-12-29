package auth

import (
	"encoding/base64"
	"testing"
)

func TestParseIDTokenEmail(t *testing.T) {
	for payload, want := range map[string]string{
		`{"sub":"1","email":"a@example.com","email_verified":true}`:  "a@example.com",
		`{"sub":"1","email":"a@example.com","email_verified":false}`: "",
		`{"sub":"1","email":"a@example.com"}`:                        "",
	} {
		claims, err := parseIDToken("header." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".signature")
		if err != nil {
			t.Fatal(err)
		}
		if claims.Sub != "1" || claims.Email != want {
			t.Errorf("%s: got %+v", payload, claims)
		}
	}
}
