// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// ListIssueTypes lists all issue types for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-types?apiVersion=2022-11-28#list-issue-types
//
//meta:operation GET /user/issue-types
func (s *UsersService) ListIssueTypes(ctx context.Context) ([]*IssueType, *Response, error) {
	u := "user/issue-types"

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var issueTypes []*IssueType
	resp, err := s.client.Do(req, &issueTypes)
	if err != nil {
		return nil, resp, err
	}

	return issueTypes, resp, nil
}

// CreateIssueType creates an issue type for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-types?apiVersion=2022-11-28#create-an-issue-type
//
//meta:operation POST /user/issue-types
func (s *UsersService) CreateIssueType(ctx context.Context, body CreateIssueTypeRequest) (*IssueType, *Response, error) {
	u := "user/issue-types"

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var issueType *IssueType
	resp, err := s.client.Do(req, &issueType)
	if err != nil {
		return nil, resp, err
	}

	return issueType, resp, nil
}

// UpdateIssueType updates an issue type for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-types?apiVersion=2022-11-28#update-an-issue-type
//
//meta:operation PUT /user/issue-types/{issue_type_id}
func (s *UsersService) UpdateIssueType(ctx context.Context, issueTypeID int64, body UpdateIssueTypeRequest) (*IssueType, *Response, error) {
	u := fmt.Sprintf("user/issue-types/%v", issueTypeID)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, nil, err
	}

	var issueType *IssueType
	resp, err := s.client.Do(req, &issueType)
	if err != nil {
		return nil, resp, err
	}

	return issueType, resp, nil
}

// DeleteIssueType deletes an issue type for the authenticated user.
//
// GitHub API docs: https://docs.github.com/rest/users/issue-types?apiVersion=2022-11-28#delete-an-issue-type
//
//meta:operation DELETE /user/issue-types/{issue_type_id}
func (s *UsersService) DeleteIssueType(ctx context.Context, issueTypeID int64) (*Response, error) {
	u := fmt.Sprintf("user/issue-types/%v", issueTypeID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
