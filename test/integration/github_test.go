// Copyright 2014 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build integration

package integration

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"testing"

	"github.com/google/go-github/v93/github"
)

// client is a github.Client with the default http.Client. It is authorized if auth is true.
// auth indicates whether tests are being run with an OAuth token
// that is defined in the GITHUB_AUTH_TOKEN environment variable.
var client, auth = sync.OnceValues(func() (*github.Client, bool) {
	token := os.Getenv("GITHUB_AUTH_TOKEN")
	if token == "" {
		c, err := github.NewClient()
		if err != nil {
			log.Fatalf("Error creating GitHub client: %v", err)
		}
		return c, false
	}

	c, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		log.Fatalf("Error creating GitHub client with token: %v", err)
	}
	return c, true
})()

func skipIfMissingAuth(t *testing.T) {
	if !auth {
		t.Skipf("No OAuth token - skipping portions of %v\n", t.Name())
	}
}

// skipIfWriteDisabled skips the rest of the test unless the
// GITHUB_TEST_WRITE environment variable is "true". Call it before the test
// creates, changes or deletes any data, so that running the tests with a
// token does not change the token owner's account unless they ask for it.
func skipIfWriteDisabled(t *testing.T) {
	t.Helper()
	if os.Getenv("GITHUB_TEST_WRITE") != "true" {
		t.Skipf("GITHUB_TEST_WRITE is not \"true\" - skipping the parts of %v that modify data", t.Name())
	}
}

func createRandomTestRepository(t *testing.T, owner string, autoinit bool) *github.Repository {
	t.Helper()
	skipIfWriteDisabled(t)

	// determine the owner to use if one wasn't specified
	if owner == "" {
		owner = os.Getenv("GITHUB_OWNER")
	}
	// an empty org creates the repository for the authenticated user
	org := owner
	if owner == "" {
		me, _, err := client.Users.Get(t.Context(), "")
		if err != nil {
			t.Fatalf("Users.Get returned error: %v", err)
		}
		owner = *me.Login
	}

	// create random repo name that does not currently exist
	var repoName string
	for {
		repoName = fmt.Sprintf("test-%v", rand.Int())
		_, resp, err := client.Repositories.Get(t.Context(), owner, repoName)
		if err != nil {
			if resp.StatusCode == http.StatusNotFound {
				// found a nonexistent repo, perfect
				break
			}

			t.Fatalf("Repositories.Get returned error: %v", err)
		}
	}

	// create the repository
	repo, _, err := client.Repositories.Create(
		t.Context(),
		org,
		github.CreateRepositoryRequest{
			Name:     repoName,
			AutoInit: &autoinit,
		},
	)
	if err != nil {
		t.Fatalf("Repositories.Create returned error: %v", err)
	}

	// delete the repository when the test ends, even if it fails
	t.Cleanup(func() {
		// t.Context is canceled before cleanup functions run.
		resp, err := client.Repositories.Delete(context.WithoutCancel(t.Context()), owner, repoName)
		if err != nil && (resp == nil || resp.StatusCode != http.StatusNotFound) {
			t.Errorf("Repositories.Delete(%q, %q) returned error: %v", owner, repoName, err)
		}
	})

	return repo
}
