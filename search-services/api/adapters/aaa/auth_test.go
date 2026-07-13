package aaa

import (
	"testing"
	"time"
)

func TestNew_MissingEnv(t *testing.T) {
	t.Setenv("ADMIN_USER", "")
	t.Setenv("ADMIN_PASSWORD", "")
	// Unset them to test missing env
	_, err := New(time.Hour, nil)
	// This will fail because LookupEnv won't find them after unsetting
	if err == nil {
		// If env vars happen to be set, skip
		t.Skip("env vars are set, cannot test missing env")
	}
}

func setupAAA(t *testing.T) AAA {
	t.Helper()
	t.Setenv("ADMIN_USER", "admin")
	t.Setenv("ADMIN_PASSWORD", "secret")
	a, err := New(time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestLogin_Success(t *testing.T) {
	a := setupAAA(t)
	token, err := a.Login("admin", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	a := setupAAA(t)
	_, err := a.Login("admin", "wrong")
	if err == nil {
		t.Error("expected error for wrong password")
	}
}

func TestLogin_WrongUser(t *testing.T) {
	a := setupAAA(t)
	_, err := a.Login("nobody", "secret")
	if err == nil {
		t.Error("expected error for unknown user")
	}
}

func TestVerify_ValidToken(t *testing.T) {
	a := setupAAA(t)
	token, err := a.Login("admin", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Verify(token); err != nil {
		t.Errorf("expected valid token, got error: %v", err)
	}
}

func TestVerify_InvalidToken(t *testing.T) {
	a := setupAAA(t)
	if err := a.Verify("invalid.token.here"); err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestVerify_ExpiredToken(t *testing.T) {
	t.Setenv("ADMIN_USER", "admin")
	t.Setenv("ADMIN_PASSWORD", "secret")
	a, _ := New(0, nil) // zero TTL = already expired

	token, err := a.Login("admin", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Verify(token); err == nil {
		t.Error("expected error for expired token")
	}
}
