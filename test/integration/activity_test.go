// Copyright 2014 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build integration

package integration

import (
	"slices"
	"testing"

	"github.com/google/go-github/v94/github"
)

// createActivityTestRepository creates a repository owned by the authenticated
// user. Listing stargazers and watchers is limited to the repository's admins
// and collaborators, so these tests cannot use a repository that the user does
// not own.
func createActivityTestRepository(t *testing.T) (owner, repo string) {
	t.Helper()

	r := createRandomTestRepository(t, "", false)
	return r.GetOwner().GetLogin(), r.GetName()
}

func TestActivity_Starring(t *testing.T) {
	skipIfMissingAuth(t)
	skipIfWriteDisabled(t)
	owner, repo := createActivityTestRepository(t)

	// a new repository is not starred
	star, _, err := client.Activity.IsStarred(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.IsStarred returned error: %v", err)
	}
	if star {
		t.Fatalf("Already starring %v/%v.", owner, repo)
	}

	// star the target repository
	_, err = client.Activity.Star(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.Star returned error: %v", err)
	}

	// check again and verify starred
	star, _, err = client.Activity.IsStarred(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.IsStarred returned error: %v", err)
	}
	if !star {
		t.Fatalf("Not starred %v/%v after starring it.", owner, repo)
	}

	stargazers, _, err := client.Activity.ListStargazers(t.Context(), owner, repo, nil)
	if err != nil {
		t.Fatalf("Activity.ListStargazers returned error: %v", err)
	}
	if len(stargazers) != 1 || stargazers[0].GetUser().GetLogin() != owner {
		t.Errorf("Activity.ListStargazers(%q, %q) returned %v, want only %v", owner, repo, stargazers, owner)
	}

	// unstar
	_, err = client.Activity.Unstar(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.Unstar returned error: %v", err)
	}

	// check again and verify not starred
	star, _, err = client.Activity.IsStarred(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.IsStarred returned error: %v", err)
	}
	if star {
		t.Fatalf("Still starred %v/%v after unstarring it.", owner, repo)
	}
}

func deleteSubscription(t *testing.T, owner, repo string) {
	t.Helper()

	// delete subscription
	_, err := client.Activity.DeleteRepositorySubscription(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.DeleteRepositorySubscription returned error: %v", err)
	}

	// check again and verify not watching
	sub, _, err := client.Activity.GetRepositorySubscription(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.GetRepositorySubscription returned error: %v", err)
	}
	if sub != nil {
		t.Fatalf("Still watching %v/%v after deleting subscription.", owner, repo)
	}
}

func createSubscription(t *testing.T, owner, repo string) {
	t.Helper()

	// watch the target repository
	body := github.SetRepositorySubscriptionRequest{Subscribed: new(true)}
	_, _, err := client.Activity.SetRepositorySubscription(t.Context(), owner, repo, body)
	if err != nil {
		t.Fatalf("Activity.SetRepositorySubscription returned error: %v", err)
	}

	// check again and verify watching
	sub, _, err := client.Activity.GetRepositorySubscription(t.Context(), owner, repo)
	if err != nil {
		t.Fatalf("Activity.GetRepositorySubscription returned error: %v", err)
	}
	if sub == nil || !*sub.Subscribed {
		t.Fatalf("Not watching %v/%v after setting subscription.", owner, repo)
	}
}

func TestActivity_Watching(t *testing.T) {
	skipIfMissingAuth(t)
	skipIfWriteDisabled(t)
	owner, repo := createActivityTestRepository(t)

	createSubscription(t, owner, repo)

	watchers, _, err := client.Activity.ListWatchers(t.Context(), owner, repo, nil)
	if err != nil {
		t.Fatalf("Activity.ListWatchers returned error: %v", err)
	}
	if !slices.ContainsFunc(watchers, func(u *github.User) bool { return u.GetLogin() == owner }) {
		t.Errorf("Activity.ListWatchers(%q, %q) returned %v, want it to include %v", owner, repo, watchers, owner)
	}

	deleteSubscription(t, owner, repo)
}
