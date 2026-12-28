// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// IssueFieldValuesRequest represents a request to add or set the issue field values of an issue.
type IssueFieldValuesRequest struct {
	// IssueFieldValues are the values, at most 25. An empty, non-nil slice clears all
	// values of the issue, also when it is added.
	IssueFieldValues []*IssueRequestFieldValue `json:"issue_field_values,omitzero"`
}

// ListFieldValues lists the issue field values of the specified issue.
//
// GitHub API docs: https://docs.github.com/rest/issues/issue-field-values?apiVersion=2022-11-28#list-issue-field-values-for-an-issue
//
//meta:operation GET /repos/{owner}/{repo}/issues/{issue_number}/issue-field-values
func (s *IssuesService) ListFieldValues(ctx context.Context, owner, repo string, issueNumber int64, opts *ListOptions) ([]*IssueFieldValue, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/issue-field-values", owner, repo, issueNumber)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var values []*IssueFieldValue
	resp, err := s.client.Do(req, &values)
	if err != nil {
		return nil, resp, err
	}

	return values, resp, nil
}

// AddFieldValues adds issue field values to the specified issue and keeps the values of the other
// fields. It returns all values the issue has then.
//
// GitHub API docs: https://docs.github.com/rest/issues/issue-field-values?apiVersion=2022-11-28#add-issue-field-values-to-an-issue
//
//meta:operation POST /repos/{owner}/{repo}/issues/{issue_number}/issue-field-values
func (s *IssuesService) AddFieldValues(ctx context.Context, owner, repo string, issueNumber int64, body IssueFieldValuesRequest) ([]*IssueFieldValue, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/issue-field-values", owner, repo, issueNumber)
	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var values []*IssueFieldValue
	resp, err := s.client.Do(req, &values)
	if err != nil {
		return nil, resp, err
	}

	return values, resp, nil
}

// SetFieldValues replaces all issue field values of the specified issue. It returns the values
// the issue has then.
//
// GitHub API docs: https://docs.github.com/rest/issues/issue-field-values?apiVersion=2022-11-28#set-issue-field-values-for-an-issue
//
//meta:operation PUT /repos/{owner}/{repo}/issues/{issue_number}/issue-field-values
func (s *IssuesService) SetFieldValues(ctx context.Context, owner, repo string, issueNumber int64, body IssueFieldValuesRequest) ([]*IssueFieldValue, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/issue-field-values", owner, repo, issueNumber)
	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, nil, err
	}

	var values []*IssueFieldValue
	resp, err := s.client.Do(req, &values)
	if err != nil {
		return nil, resp, err
	}

	return values, resp, nil
}

// DeleteFieldValue deletes the value of an issue field from the specified issue.
// It returns a 404 Not Found if the issue has no value for the field.
//
// GitHub API docs: https://docs.github.com/rest/issues/issue-field-values?apiVersion=2022-11-28#delete-an-issue-field-value-from-an-issue
//
//meta:operation DELETE /repos/{owner}/{repo}/issues/{issue_number}/issue-field-values/{issue_field_id}
func (s *IssuesService) DeleteFieldValue(ctx context.Context, owner, repo string, issueNumber, issueFieldID int64) (*Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issues/%v/issue-field-values/%v", owner, repo, issueNumber, issueFieldID)
	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
