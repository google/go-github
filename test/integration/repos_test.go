// Copyright 2014 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build integration

package integration

import (
	"io"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-github/v94/github"
)

func TestRepositories_CRUD(t *testing.T) {
	skipIfMissingAuth(t)
	skipIfWriteDisabled(t)

	repo := createRandomTestRepository(t, "", true)

	// update the repository description
	edited, _, err := client.Repositories.Update(t.Context(), *repo.Owner.Login, *repo.Name, github.UpdateRepositoryRequest{Description: new("description")})
	if err != nil {
		t.Fatalf("Repositories.Update() returned error: %v", err)
	}
	if got := edited.GetDescription(); got != "description" {
		t.Errorf("Repositories.Update() returned description %q, want %q", got, "description")
	}

	// delete the repository
	_, err = client.Repositories.Delete(t.Context(), *repo.Owner.Login, *repo.Name)
	if err != nil {
		t.Fatalf("Repositories.Delete() returned error: %v", err)
	}

	// verify that the repository was deleted
	_, resp, err := client.Repositories.Get(t.Context(), *repo.Owner.Login, *repo.Name)
	if err == nil {
		t.Fatal("Test repository still exists after deleting it.")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Repositories.Get() returned error: %v", err)
	}
}

func TestRepositories_BranchesTags(t *testing.T) {
	// branches
	branches, _, err := client.Repositories.ListBranches(t.Context(), "git", "git", nil)
	if err != nil {
		t.Fatalf("Repositories.ListBranches() returned error: %v", err)
	}

	if len(branches) == 0 {
		t.Fatal("Repositories.ListBranches('git', 'git') returned no branches")
	}

	_, _, err = client.Repositories.GetBranch(t.Context(), "git", "git", *branches[0].Name, 0)
	if err != nil {
		t.Fatalf("Repositories.GetBranch() returned error: %v", err)
	}

	// tags
	tags, _, err := client.Repositories.ListTags(t.Context(), "git", "git", nil)
	if err != nil {
		t.Fatalf("Repositories.ListTags() returned error: %v", err)
	}

	if len(tags) == 0 {
		t.Fatal("Repositories.ListTags('git', 'git') returned no tags")
	}
}

func TestRepositories_EditBranches(t *testing.T) {
	skipIfMissingAuth(t)
	skipIfWriteDisabled(t)

	repo := createRandomTestRepository(t, "", true)
	defaultBranch := repo.GetDefaultBranch()

	branch, _, err := client.Repositories.GetBranch(t.Context(), *repo.Owner.Login, *repo.Name, defaultBranch, 0)
	if err != nil {
		t.Fatalf("Repositories.GetBranch() returned error: %v", err)
	}

	if *branch.Protected {
		t.Fatalf("Branch %v of repo %v is already protected", defaultBranch, *repo.Name)
	}

	protectionRequest := github.UpdateBranchProtectionRequest{
		RequiredStatusChecks: &github.ProtectionRequiredStatusChecksRequest{
			Strict:   true,
			Contexts: []string{"continuous-integration"},
		},
		RequiredPullRequestReviews: &github.PullRequestReviewsEnforcementRequest{
			DismissStaleReviews: true,
		},
		EnforceAdmins: true,
		// TODO: Only organization repositories can have users and team restrictions.
		//       In order to be able to test these Restrictions, need to add support
		//       for creating temporary organization repositories.
		Restrictions:     nil,
		BlockCreations:   new(false),
		LockBranch:       new(false),
		AllowForkSyncing: new(false),
	}

	protection, _, err := client.Repositories.UpdateBranchProtection(t.Context(), *repo.Owner.Login, *repo.Name, defaultBranch, protectionRequest)
	if err != nil {
		t.Fatalf("Repositories.UpdateBranchProtection() returned error: %v", err)
	}

	if protection.RequiredStatusChecks == nil {
		t.Fatal("Repositories.UpdateBranchProtection() returned no required status checks")
	}
	// compare only the settings in the request: the response also has URLs
	// and the defaults of settings that the request leaves out
	got := &github.Protection{
		RequiredStatusChecks: &github.RequiredStatusChecks{
			Strict:   protection.RequiredStatusChecks.Strict,
			Contexts: protection.RequiredStatusChecks.Contexts,
		},
		RequiredPullRequestReviews: protection.RequiredPullRequestReviews,
		EnforceAdmins:              protection.EnforceAdmins,
		Restrictions:               protection.Restrictions,
		BlockCreations:             protection.BlockCreations,
		LockBranch:                 protection.LockBranch,
		AllowForkSyncing:           protection.AllowForkSyncing,
	}
	want := &github.Protection{
		RequiredStatusChecks: &github.RequiredStatusChecks{
			Strict:   true,
			Contexts: []string{"continuous-integration"},
		},
		RequiredPullRequestReviews: &github.PullRequestReviewsEnforcement{
			DismissStaleReviews:          true,
			RequiredApprovingReviewCount: 0,
		},
		EnforceAdmins: &github.AdminEnforcement{
			URL:     new("https://api.github.com/repos/" + *repo.Owner.Login + "/" + *repo.Name + "/branches/" + defaultBranch + "/protection/enforce_admins"),
			Enabled: true,
		},
		Restrictions: nil,
		BlockCreations: &github.BlockCreations{
			Enabled: new(false),
		},
		LockBranch: &github.LockBranch{
			Enabled: new(false),
		},
		AllowForkSyncing: &github.AllowForkSyncing{
			Enabled: new(false),
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Repositories.UpdateBranchProtection() mismatch (-want +got):\n%v", diff)
	}
}

func TestRepositories_ListByAuthenticatedUser(t *testing.T) {
	skipIfMissingAuth(t)

	_, _, err := client.Repositories.ListByAuthenticatedUser(t.Context(), nil)
	if err != nil {
		t.Fatalf("Repositories.ListByAuthenticatedUser() returned error: %v", err)
	}
}

func TestRepositories_ListByUser(t *testing.T) {
	_, _, err := client.Repositories.ListByUser(t.Context(), "google", nil)
	if err != nil {
		t.Fatalf("Repositories.ListByUser('google') returned error: %v", err)
	}

	opt := github.RepositoryListByUserOptions{Sort: "created"}
	repos, _, err := client.Repositories.ListByUser(t.Context(), "google", &opt)
	if err != nil {
		t.Fatalf("Repositories.List('google') with Sort opt returned error: %v", err)
	}
	for i, repo := range repos {
		if i > 0 && (*repos[i-1].CreatedAt).Time.Before((*repo.CreatedAt).Time) {
			t.Fatal("Repositories.ListByUser('google') with default descending Sort returned incorrect order")
		}
	}
}

func TestRepositories_DownloadReleaseAsset(t *testing.T) {
	skipIfMissingAuth(t)

	rc, _, err := client.Repositories.DownloadReleaseAsset(t.Context(), "andersjanmyr", "goose", 484892, http.DefaultClient)
	if err != nil {
		t.Fatalf("Repositories.DownloadReleaseAsset(andersjanmyr, goose, 484892, true) returned error: %v", err)
	}
	defer func() { _ = rc.Close() }()
	_, err = io.Copy(io.Discard, rc)
	if err != nil {
		t.Fatalf("Repositories.DownloadReleaseAsset(andersjanmyr, goose, 484892, true) returned error: %v", err)
	}
}

func TestRepositories_Autolinks(t *testing.T) {
	skipIfMissingAuth(t)
	skipIfWriteDisabled(t)

	repo := createRandomTestRepository(t, "", true)

	body := github.CreateAutolinkRequest{
		KeyPrefix:      "TICKET-",
		URLTemplate:    "https://example.com/TICKET?query=<num>",
		IsAlphanumeric: new(false),
	}

	actionlink, _, err := client.Repositories.CreateAutolink(t.Context(), *repo.Owner.Login, *repo.Name, body)
	if err != nil {
		t.Fatalf("Repositories.CreateAutolink() returned error: %v", err)
	}

	if !cmp.Equal(actionlink.GetKeyPrefix(), body.KeyPrefix) ||
		!cmp.Equal(actionlink.GetURLTemplate(), body.URLTemplate) ||
		!cmp.Equal(actionlink.IsAlphanumeric, body.IsAlphanumeric) {
		t.Errorf("Repositories.CreateAutolink() returned %+v, want %+v", actionlink, body)
	}
}
