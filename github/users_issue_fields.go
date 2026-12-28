// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// ListIssueFields lists all issue fields for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-fields?apiVersion=2022-11-28#list-issue-fields
//
//meta:operation GET /user/issue-fields
func (s *UsersService) ListIssueFields(ctx context.Context) ([]*IssueField, *Response, error) {
	u := "user/issue-fields"

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var issueFields []*IssueField
	resp, err := s.client.Do(req, &issueFields)
	if err != nil {
		return nil, resp, err
	}

	return issueFields, resp, nil
}

// CreateIssueField creates an issue field for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-fields?apiVersion=2022-11-28#create-an-issue-field
//
//meta:operation POST /user/issue-fields
func (s *UsersService) CreateIssueField(ctx context.Context, body CreateIssueFieldRequest) (*IssueField, *Response, error) {
	u := "user/issue-fields"

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var issueField *IssueField
	resp, err := s.client.Do(req, &issueField)
	if err != nil {
		return nil, resp, err
	}

	return issueField, resp, nil
}

// DeleteIssueField deletes an issue field for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-fields?apiVersion=2022-11-28#delete-an-issue-field
//
//meta:operation DELETE /user/issue-fields/{issue_field_id}
func (s *UsersService) DeleteIssueField(ctx context.Context, issueFieldID int64) (*Response, error) {
	u := fmt.Sprintf("user/issue-fields/%v", issueFieldID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// UpdateIssueField updates an issue field for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-fields?apiVersion=2022-11-28#update-an-issue-field
//
//meta:operation PATCH /user/issue-fields/{issue_field_id}
func (s *UsersService) UpdateIssueField(ctx context.Context, issueFieldID int64, body UpdateIssueFieldRequest) (*IssueField, *Response, error) {
	u := fmt.Sprintf("user/issue-fields/%v", issueFieldID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var issueField *IssueField
	resp, err := s.client.Do(req, &issueField)
	if err != nil {
		return nil, resp, err
	}

	return issueField, resp, nil
}
