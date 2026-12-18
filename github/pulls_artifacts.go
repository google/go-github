// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// PullRequestArtifactActor represents a user or integration associated with a pull request artifact.
type PullRequestArtifactActor struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
}

// PullRequestArtifact represents an artifact attached to a pull request.
type PullRequestArtifact struct {
	ID             int64                     `json:"id"`
	Number         int                       `json:"number"`
	Type           string                    `json:"type"`
	Name           string                    `json:"name"`
	Body           string                    `json:"body"`
	CommitOID      *string                   `json:"commit_oid"`
	Creator        PullRequestArtifactActor  `json:"creator"`
	UpdatedByActor *PullRequestArtifactActor `json:"updated_by_actor"`
	CreatedAt      *Timestamp                `json:"created_at"`
	UpdatedAt      *Timestamp                `json:"updated_at"`
}

func (a PullRequestArtifact) String() string {
	return Stringify(a)
}

// PullRequestArtifactVersion represents a retained version of a pull request artifact.
type PullRequestArtifactVersion struct {
	Version   int                       `json:"version"`
	Name      string                    `json:"name"`
	Body      string                    `json:"body"`
	CommitOID *string                   `json:"commit_oid"`
	Actor     *PullRequestArtifactActor `json:"actor"`
	CreatedAt *Timestamp                `json:"created_at"`
}

func (v PullRequestArtifactVersion) String() string {
	return Stringify(v)
}

// PullRequestArtifactWithVersions contains an artifact and a page of its retained versions.
type PullRequestArtifactWithVersions struct {
	Artifact    PullRequestArtifact           `json:"artifact"`
	Versions    []*PullRequestArtifactVersion `json:"versions"`
	HasNextPage bool                          `json:"has_next_page"`
}

func (a PullRequestArtifactWithVersions) String() string {
	return Stringify(a)
}

// PullRequestArtifactListOptions specifies optional parameters to
// PullRequestsService.ListArtifacts.
type PullRequestArtifactListOptions struct {
	CommitOID string `url:"commit_oid,omitempty"`
	ListOptions
}

// CreatePullRequestArtifactRequest specifies an artifact to create or replace.
type CreatePullRequestArtifactRequest struct {
	// Type can be "generic" or "embedded_html".
	Type      *string `json:"type,omitempty"`
	Body      string  `json:"body"`
	CommitOID *string `json:"commit_oid,omitempty"`
}

// UpdatePullRequestArtifactRequest specifies changes to a pull request artifact.
// Nil fields preserve the existing value.
type UpdatePullRequestArtifactRequest struct {
	Body      *string `json:"body,omitempty"`
	CommitOID *string `json:"commit_oid,omitempty"`
}

// ListArtifacts lists artifacts attached to a pull request.
//
// GitHub API docs: https://docs.github.com/rest/pulls/artifacts?apiVersion=2022-11-28#list-pull-request-artifacts
//
//meta:operation GET /repos/{owner}/{repo}/pulls/{pull_number}/artifacts
func (s *PullRequestsService) ListArtifacts(ctx context.Context, owner, repo string, pullNumber int, opts *PullRequestArtifactListOptions) ([]*PullRequestArtifact, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pulls/%v/artifacts", owner, repo, pullNumber)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var artifacts []*PullRequestArtifact
	resp, err := s.client.Do(req, &artifacts)
	if err != nil {
		return nil, resp, err
	}

	return artifacts, resp, nil
}

// GetArtifact gets an artifact and a page of its retained versions by artifact number.
//
// GitHub API docs: https://docs.github.com/rest/pulls/artifacts?apiVersion=2022-11-28#get-a-pull-request-artifact
//
//meta:operation GET /repos/{owner}/{repo}/pulls/{pull_number}/artifacts/{identifier}
func (s *PullRequestsService) GetArtifact(ctx context.Context, owner, repo string, pullNumber, artifactNumber int, opts *ListOptions) (*PullRequestArtifactWithVersions, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pulls/%v/artifacts/%v", owner, repo, pullNumber, artifactNumber)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var artifact *PullRequestArtifactWithVersions
	resp, err := s.client.Do(req, &artifact)
	if err != nil {
		return nil, resp, err
	}

	return artifact, resp, nil
}

// CreateOrUpdateArtifact creates or replaces the authenticated user's artifact by name.
//
// GitHub API docs: https://docs.github.com/rest/pulls/artifacts?apiVersion=2022-11-28#create-or-update-a-pull-request-artifact
//
//meta:operation PUT /repos/{owner}/{repo}/pulls/{pull_number}/artifacts/{identifier}
func (s *PullRequestsService) CreateOrUpdateArtifact(ctx context.Context, owner, repo string, pullNumber int, name string, body CreatePullRequestArtifactRequest) (*PullRequestArtifact, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pulls/%v/artifacts/%v", owner, repo, pullNumber, name)
	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, nil, err
	}

	var artifact *PullRequestArtifact
	resp, err := s.client.Do(req, &artifact)
	if err != nil {
		return nil, resp, err
	}

	return artifact, resp, nil
}

// UpdateArtifact updates an artifact by its number or name.
//
// GitHub API docs: https://docs.github.com/rest/pulls/artifacts?apiVersion=2022-11-28#update-a-pull-request-artifact
//
//meta:operation PATCH /repos/{owner}/{repo}/pulls/{pull_number}/artifacts/{identifier}
func (s *PullRequestsService) UpdateArtifact(ctx context.Context, owner, repo string, pullNumber int, identifier string, body UpdatePullRequestArtifactRequest) (*PullRequestArtifact, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pulls/%v/artifacts/%v", owner, repo, pullNumber, identifier)
	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var artifact *PullRequestArtifact
	resp, err := s.client.Do(req, &artifact)
	if err != nil {
		return nil, resp, err
	}

	return artifact, resp, nil
}

// DeleteArtifact deletes an artifact by its number or name.
//
// GitHub API docs: https://docs.github.com/rest/pulls/artifacts?apiVersion=2022-11-28#delete-a-pull-request-artifact
//
//meta:operation DELETE /repos/{owner}/{repo}/pulls/{pull_number}/artifacts/{identifier}
func (s *PullRequestsService) DeleteArtifact(ctx context.Context, owner, repo string, pullNumber int, identifier string) (*Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pulls/%v/artifacts/%v", owner, repo, pullNumber, identifier)
	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
