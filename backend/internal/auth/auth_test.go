package auth

import (
	"testing"
	"time"
)

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("s3cret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "s3cret-pass") {
		t.Fatal("correct password rejected")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("wrong password accepted")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	tm, _ := NewTokenManager("test-secret", time.Hour)
	tok, exp, err := tm.Issue("user-1", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if time.Until(exp) <= 0 {
		t.Fatal("expiry should be in the future")
	}
	c, err := tm.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != "user-1" || c.Username != "alice" {
		t.Fatalf("unexpected claims %+v", c)
	}
}

func TestTokenRejectsWrongSecretAndExpiry(t *testing.T) {
	a, _ := NewTokenManager("secret-a", time.Hour)
	b, _ := NewTokenManager("secret-b", time.Hour)
	tok, _, _ := a.Issue("u", "n")
	if _, err := b.Parse(tok); err == nil {
		t.Fatal("token signed with another secret must be rejected")
	}

	expired, _ := NewTokenManager("secret-a", -time.Minute)
	old, _, _ := expired.Issue("u", "n")
	if _, err := a.Parse(old); err == nil {
		t.Fatal("expired token must be rejected")
	}
}
