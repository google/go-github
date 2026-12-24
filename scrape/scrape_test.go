// Copyright 2013 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scrape

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// set up a test HTTP server along with a scrape.Client that is configured to
// talk to that test server. Tests should register handlers on the mux which
// provide mock responses for the GitHub pages being tested.
func setup(t *testing.T) (client *Client, mux *http.ServeMux) {
	t.Helper()
	mux = http.NewServeMux()
	server := httptest.NewServer(mux)

	// Use a transport dedicated to this test rather than the shared
	// http.DefaultTransport. httptest.Server.Close closes idle connections on
	// http.DefaultTransport, which would otherwise race with the requests of
	// other tests running in parallel.
	client = NewClient(http.DefaultTransport.(*http.Transport).Clone())
	client.baseURL, _ = url.Parse(server.URL + "/")

	t.Cleanup(server.Close)

	return client, mux
}

func copyTestFile(t *testing.T, w io.Writer, filename string) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", filename))
	if err != nil {
		t.Fatalf("unable to open test file: %v", err)
	}
	_, err = io.Copy(w, f)
	if err != nil {
		t.Errorf("failure copying test file: %v", err)
	}
	err = f.Close()
	if err != nil {
		t.Errorf("failure closing test file: %v", err)
	}
}

func TestGetRejectsNonOKResponse(t *testing.T) {
	t.Parallel()

	client, mux := setup(t)
	mux.HandleFunc("/some/page", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "upstream failure", http.StatusInternalServerError)
	})

	if _, err := client.get("/some/page"); err == nil {
		t.Fatal("get() returned no error for a 500 response, want an error naming the status")
	} else if !strings.Contains(err.Error(), "500") {
		t.Fatalf("get() error = %q, want it to name the 500 status", err)
	}
}

const testOTPSeed = "ABCDEFGHIJKLMNOP"

const loginFormHTML = `<html><body><form action="/session" method="post">` +
	`<input type="hidden" name="authenticity_token" value="tok">` +
	`<input type="text" name="login"><input type="password" name="password">` +
	`</form></body></html>`

func TestAuthenticateReportsRejectedLogin(t *testing.T) {
	t.Parallel()

	client, mux := setup(t)
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(loginFormHTML))
	})
	// A rejected login re-renders the login form with status 200.
	mux.HandleFunc("/session", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(loginFormHTML))
	})

	if err := client.Authenticate("someone", "wrong-password", ""); err == nil {
		t.Fatal("Authenticate returned no error when the login form came back")
	}
}

const otpFormHTML = `<html><body><form action="/sessions/two-factor" method="post">` +
	`<input type="hidden" name="authenticity_token" value="tok">` +
	`<input type="text" name="otp">` +
	`</form></body></html>`

// setupTwoFactorLogin wires a test server that accepts the password and then
// asks for a one-time code, the way GitHub does for an account with two-factor
// authentication enabled. acceptCode decides whether the submitted code is
// accepted or the form is re-rendered.
func setupTwoFactorLogin(t *testing.T, acceptCode bool) *Client {
	t.Helper()

	client, mux := setup(t)
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(loginFormHTML))
	})
	mux.HandleFunc("/session", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/sessions/two-factor/app", http.StatusSeeOther)
	})
	mux.HandleFunc("/sessions/two-factor/app", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(otpFormHTML))
	})
	mux.HandleFunc("/sessions/two-factor", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(otpFormHTML))
			return
		}
		if acceptCode {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		// A rejected code sends the browser back to the challenge, which
		// re-renders the form with status 200.
		http.Redirect(w, r, "/sessions/two-factor/app", http.StatusSeeOther)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><body>dashboard</body></html>`))
	})
	return client
}

func TestAuthenticateReportsRejectedOneTimeCode(t *testing.T) {
	t.Parallel()

	client := setupTwoFactorLogin(t, false)
	if err := client.Authenticate("someone", "right-password", testOTPSeed); err == nil {
		t.Fatal("Authenticate returned no error when the two-factor form came back")
	}
}

func TestAuthenticateAcceptsOneTimeCode(t *testing.T) {
	t.Parallel()

	client := setupTwoFactorLogin(t, true)
	if err := client.Authenticate("someone", "right-password", testOTPSeed); err != nil {
		t.Fatalf("Authenticate returned an error for an accepted one-time code: %v", err)
	}
}

func TestAuthenticateRequiresSeedForTwoFactorAccount(t *testing.T) {
	t.Parallel()

	client := setupTwoFactorLogin(t, true)
	if err := client.Authenticate("someone", "right-password", ""); err == nil {
		t.Fatal("Authenticate returned no error for a two-factor account without an OTP seed")
	}
}

func TestAuthenticateAcceptsSuccessfulLogin(t *testing.T) {
	t.Parallel()

	client, mux := setup(t)
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(loginFormHTML))
	})
	mux.HandleFunc("/session", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><body>dashboard</body></html>`))
	})

	if err := client.Authenticate("someone", "right-password", ""); err != nil {
		t.Fatalf("Authenticate returned an error for a successful login: %v", err)
	}
}
