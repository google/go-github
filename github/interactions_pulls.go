// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// PullRequestCreationCap represents the limit on the number of open pull requests
// that a user can have at one time in a repository or an organization.
type PullRequestCreationCap struct {
	Enabled             bool `json:"enabled"`
	MaxOpenPullRequests int  `json:"max_open_pull_requests"`
	// IncludeDrafts is whether draft pull requests count toward the cap.
	IncludeDrafts bool `json:"include_drafts"`
}

// UpdatePullRequestCreationCapRequest represents a request to update a pull request creation cap.
type UpdatePullRequestCreationCapRequest struct {
	Enabled bool `json:"enabled"`
	// MaxOpenPullRequests is the maximum number of open pull requests
	// that a user can have at one time. It must be between 1 and 1000.
	MaxOpenPullRequests *int `json:"max_open_pull_requests,omitempty"`
	// IncludeDrafts is whether draft pull requests count toward the cap.
	IncludeDrafts *bool `json:"include_drafts,omitempty"`
}

// PullRequestCreationCapBypassUsersRequest represents a request to add users to
// or remove users from the pull request creation cap bypass list of a repository.
type PullRequestCreationCapBypassUsersRequest struct {
	// Users are the logins of the users. A request can have at most 100 users.
	Users []string `json:"users"`
}

// GetPullRequestCreationCapForRepo gets the pull request creation cap of a repository.
//
// GitHub API docs: https://docs.github.com/rest/interactions/repos?apiVersion=2022-11-28#get-pull-request-creation-cap-for-a-repository
//
//meta:operation GET /repos/{owner}/{repo}/interaction-limits/pulls/creation-cap
func (s *InteractionsService) GetPullRequestCreationCapForRepo(ctx context.Context, owner, repo string) (*PullRequestCreationCap, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/interaction-limits/pulls/creation-cap", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var creationCap *PullRequestCreationCap
	resp, err := s.client.Do(req, &creationCap)
	if err != nil {
		return nil, resp, err
	}

	return creationCap, resp, nil
}

// UpdatePullRequestCreationCapForRepo updates the pull request creation cap of a repository.
//
// GitHub API docs: https://docs.github.com/rest/interactions/repos?apiVersion=2022-11-28#update-pull-request-creation-cap-for-a-repository
//
//meta:operation PATCH /repos/{owner}/{repo}/interaction-limits/pulls/creation-cap
func (s *InteractionsService) UpdatePullRequestCreationCapForRepo(ctx context.Context, owner, repo string, body UpdatePullRequestCreationCapRequest) (*PullRequestCreationCap, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/interaction-limits/pulls/creation-cap", owner, repo)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var creationCap *PullRequestCreationCap
	resp, err := s.client.Do(req, &creationCap)
	if err != nil {
		return nil, resp, err
	}

	return creationCap, resp, nil
}

// GetPullRequestCreationCapForOrg gets the pull request creation cap of an organization.
// The cap applies to all public repositories in the organization.
//
// GitHub API docs: https://docs.github.com/rest/interactions/orgs?apiVersion=2022-11-28#get-pull-request-creation-cap-for-an-org
//
//meta:operation GET /orgs/{org}/interaction-limits/pulls/creation-cap
func (s *InteractionsService) GetPullRequestCreationCapForOrg(ctx context.Context, org string) (*PullRequestCreationCap, *Response, error) {
	u := fmt.Sprintf("orgs/%v/interaction-limits/pulls/creation-cap", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var creationCap *PullRequestCreationCap
	resp, err := s.client.Do(req, &creationCap)
	if err != nil {
		return nil, resp, err
	}

	return creationCap, resp, nil
}

// UpdatePullRequestCreationCapForOrg updates the pull request creation cap of an organization.
// The cap applies to all public repositories in the organization.
//
// GitHub API docs: https://docs.github.com/rest/interactions/orgs?apiVersion=2022-11-28#update-pull-request-creation-cap-for-an-org
//
//meta:operation PATCH /orgs/{org}/interaction-limits/pulls/creation-cap
func (s *InteractionsService) UpdatePullRequestCreationCapForOrg(ctx context.Context, org string, body UpdatePullRequestCreationCapRequest) (*PullRequestCreationCap, *Response, error) {
	u := fmt.Sprintf("orgs/%v/interaction-limits/pulls/creation-cap", org)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var creationCap *PullRequestCreationCap
	resp, err := s.client.Do(req, &creationCap)
	if err != nil {
		return nil, resp, err
	}

	return creationCap, resp, nil
}

// ListPullRequestCreationCapBypassUsersForRepo lists the users who can create pull requests
// in a repository regardless of any pull request creation cap.
//
// GitHub API docs: https://docs.github.com/rest/interactions/repos?apiVersion=2022-11-28#get-pull-request-creation-cap-bypass-list-for-a-repository
//
//meta:operation GET /repos/{owner}/{repo}/interaction-limits/pulls/bypass-list
func (s *InteractionsService) ListPullRequestCreationCapBypassUsersForRepo(ctx context.Context, owner, repo string) ([]*User, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/interaction-limits/pulls/bypass-list", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var users []*User
	resp, err := s.client.Do(req, &users)
	if err != nil {
		return nil, resp, err
	}

	return users, resp, nil
}

// AddPullRequestCreationCapBypassUsersForRepo adds users to the pull request creation cap bypass list of a repository.
// The list can hold at most 100 users.
//
// GitHub API docs: https://docs.github.com/rest/interactions/repos?apiVersion=2022-11-28#add-users-to-the-pull-request-creation-cap-bypass-list-for-a-repository
//
//meta:operation PUT /repos/{owner}/{repo}/interaction-limits/pulls/bypass-list
func (s *InteractionsService) AddPullRequestCreationCapBypassUsersForRepo(ctx context.Context, owner, repo string, body PullRequestCreationCapBypassUsersRequest) (*Response, error) {
	u := fmt.Sprintf("repos/%v/%v/interaction-limits/pulls/bypass-list", owner, repo)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// RemovePullRequestCreationCapBypassUsersFromRepo removes users from the pull request creation cap bypass list of a repository.
//
// GitHub API docs: https://docs.github.com/rest/interactions/repos?apiVersion=2022-11-28#remove-users-from-the-pull-request-creation-cap-bypass-list-for-a-repository
//
//meta:operation DELETE /repos/{owner}/{repo}/interaction-limits/pulls/bypass-list
func (s *InteractionsService) RemovePullRequestCreationCapBypassUsersFromRepo(ctx context.Context, owner, repo string, body PullRequestCreationCapBypassUsersRequest) (*Response, error) {
	u := fmt.Sprintf("repos/%v/%v/interaction-limits/pulls/bypass-list", owner, repo)

	req, err := s.client.NewRequest(ctx, "DELETE", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
