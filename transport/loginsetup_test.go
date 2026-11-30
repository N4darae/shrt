package transport

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestLogin_RunsTheProfilesSetupOnceWhenTheLoginIsRefused(t *testing.T) {
	exists, setups, calls := false, 0, 0
	spec := AuthSpec{
		Profile:   "patient",
		Procedure: "svc/Login",
		Body:      func() ([]byte, error) { return []byte(`{}`), nil },
		TokenPath: "access_token",
		Setup: func(ctx context.Context) error {
			setups++
			exists = true
			return nil
		},
	}
	login := func(ctx context.Context, c *Call) (*Result, error) {
		calls++
		if !exists {
			return &Result{Status: 200, Body: []byte(`{"result":{"code":"INVALID_CREDENTIALS"},"access_token":""}`)}, nil
		}
		return &Result{Status: 200, Body: []byte(`{"access_token":"tok"}`)}, nil
	}
	tok, err := NewLoginTokenSource(spec, login).Token(context.Background())
	if err != nil || tok != "tok" || setups != 1 || calls != 2 {
		t.Fatalf("a login refused because the account does not exist yet runs setup, then logs in again: "+
			"token %q, err %v, %d setup(s), %d login(s)", tok, err, setups, calls)
	}

	setups, calls, exists = 0, 0, false
	spec.Setup = func(ctx context.Context) error {
		setups++
		return errors.New("setup chain a0-seed did not pass")
	}
	_, err = NewLoginTokenSource(spec, login).Token(context.Background())
	if err == nil || !strings.Contains(err.Error(), "a0-seed") || !strings.Contains(err.Error(), `"patient"`) || setups != 1 || calls != 1 {
		t.Fatalf("a setup that fails is reported with the login it was for, and the login is not tried again: "+
			"err %v, %d setup(s), %d login(s)", err, setups, calls)
	}
}
