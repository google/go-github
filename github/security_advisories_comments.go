// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
	"time"
)

// RepoAdvisoryComment represents a comment on a repository security advisory.
type RepoAdvisoryComment struct {
	ID                int64     `json:"id"`
	NodeID            string    `json:"node_id"`
	URL               string    `json:"url"`
	HTMLURL           string    `json:"html_url"`
	Body              string    `json:"body"`
	User              *User     `json:"user,omitempty"`
	CreatedAt         Timestamp `json:"created_at"`
	UpdatedAt         Timestamp `json:"updated_at"`
	AdvisoryURL       string    `json:"advisory_url"`
	AuthorAssociation string    `json:"author_association"`
}

func (c RepoAdvisoryComment) String() string {
	return Stringify(c)
}

// RepoAdvisoryCommentRequest specifies the parameters to the
// CreateRepositorySecurityAdvisoryComment and UpdateRepositorySecurityAdvisoryComment methods.
type RepoAdvisoryCommentRequest struct {
	// Body is the contents of the comment.
	Body string `json:"body"`
}

// ListRepositorySecurityAdvisoryCommentsOptions specifies the optional parameters
// to the SecurityAdvisoriesService.ListRepositorySecurityAdvisoryComments method.
type ListRepositorySecurityAdvisoryCommentsOptions struct {
	// Since only shows results that were last updated after the given time.
	Since *time.Time `url:"since,omitempty"`

	ListOptions
}

// ListRepositorySecurityAdvisoryComments lists comments on a repository security advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#list-repository-security-advisory-comments
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments
func (s *SecurityAdvisoriesService) ListRepositorySecurityAdvisoryComments(ctx context.Context, owner, repo, ghsaID string, opts *ListRepositorySecurityAdvisoryCommentsOptions) ([]*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments", owner, repo, ghsaID)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var comments []*RepoAdvisoryComment
	resp, err := s.client.Do(req, &comments)
	if err != nil {
		return nil, resp, err
	}

	return comments, resp, nil
}

// CreateRepositorySecurityAdvisoryComment creates a comment on a repository security advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#create-a-repository-advisory-comment
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments
func (s *SecurityAdvisoriesService) CreateRepositorySecurityAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, body RepoAdvisoryCommentRequest) (*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var comment *RepoAdvisoryComment
	resp, err := s.client.Do(req, &comment)
	if err != nil {
		return nil, resp, err
	}

	return comment, resp, nil
}

// GetRepositorySecurityAdvisoryComment gets a comment on a repository security advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#get-a-repository-advisory-comment
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}
func (s *SecurityAdvisoriesService) GetRepositorySecurityAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, commentID int64) (*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments/%v", owner, repo, ghsaID, commentID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var comment *RepoAdvisoryComment
	resp, err := s.client.Do(req, &comment)
	if err != nil {
		return nil, resp, err
	}

	return comment, resp, nil
}

// UpdateRepositorySecurityAdvisoryComment updates a comment on a repository security advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#update-a-repository-advisory-comment
//
//meta:operation PATCH /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}
func (s *SecurityAdvisoriesService) UpdateRepositorySecurityAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, commentID int64, body RepoAdvisoryCommentRequest) (*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments/%v", owner, repo, ghsaID, commentID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var comment *RepoAdvisoryComment
	resp, err := s.client.Do(req, &comment)
	if err != nil {
		return nil, resp, err
	}

	return comment, resp, nil
}
