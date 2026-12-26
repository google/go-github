// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// RelatedIssueRequest represents a request to mark an issue as related to another issue.
type RelatedIssueRequest struct {
	// IssueID is the ID of the related issue, not its number.
	IssueID int64 `json:"issue_id"`
}

// ListRelatedIssues lists the issues that are related to the specified issue.
//
// GitHub API docs: https://docs.github.com/rest/issues/issues?apiVersion=2022-11-28#list-issues-related-to-an-issue
//
//meta:operation GET /repos/{owner}/{repo}/issues/{issue_number}/relates_to
func (s *IssuesService) ListRelatedIssues(ctx context.Context, owner, repo string, issueNumber int64, opts *ListOptions) ([]*Issue, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/relates_to", owner, repo, issueNumber)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var issues []*Issue
	resp, err := s.client.Do(req, &issues)
	if err != nil {
		return nil, resp, err
	}

	return issues, resp, nil
}

// AddRelatedIssue marks an issue as related to the specified issue.
//
// GitHub API docs: https://docs.github.com/rest/issues/issues?apiVersion=2022-11-28#add-a-related-issue
//
//meta:operation POST /repos/{owner}/{repo}/issues/{issue_number}/relates_to
func (s *IssuesService) AddRelatedIssue(ctx context.Context, owner, repo string, issueNumber int64, body RelatedIssueRequest) (*Issue, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/relates_to", owner, repo, issueNumber)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var issue *Issue
	resp, err := s.client.Do(req, &issue)
	if err != nil {
		return nil, resp, err
	}

	return issue, resp, nil
}

// RemoveRelatedIssue removes the "relates to" relationship between the specified issue and a related issue.
// The relatedIssueID is the ID of the related issue, not its number.
//
// GitHub API docs: https://docs.github.com/rest/issues/issues?apiVersion=2022-11-28#remove-a-related-issue
//
//meta:operation DELETE /repos/{owner}/{repo}/issues/{issue_number}/relates_to/{issue_id}
func (s *IssuesService) RemoveRelatedIssue(ctx context.Context, owner, repo string, issueNumber, relatedIssueID int64) (*Issue, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/relates_to/%v", owner, repo, issueNumber, relatedIssueID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var issue *Issue
	resp, err := s.client.Do(req, &issue)
	if err != nil {
		return nil, resp, err
	}

	return issue, resp, nil
}
