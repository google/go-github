// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// IssueField represents a custom field that an organization or a user has defined for issues.
type IssueField struct {
	ID          *int64  `json:"id,omitempty"`
	NodeID      *string `json:"node_id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	// DataType is the type of the values of the field. Possible values are: "text", "date",
	// "single_select", "multi_select", "number".
	DataType *string `json:"data_type,omitempty"`
	// Visibility is "all" when everyone who can see an issue can see the field. Otherwise it is
	// "organization_members_only" for a field of an organization and "restricted" for a field of a user.
	Visibility *string `json:"visibility,omitempty"`
	// Options are the available options of a "single_select" or "multi_select" field.
	Options   []*IssueFieldOption `json:"options,omitempty"`
	CreatedAt *Timestamp          `json:"created_at,omitempty"`
	UpdatedAt *Timestamp          `json:"updated_at,omitempty"`
}

// IssueFieldOption represents an available option of a "single_select" or "multi_select" issue field.
type IssueFieldOption struct {
	ID          *int64     `json:"id,omitempty"`
	Name        *string    `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	Color       *string    `json:"color,omitempty"`
	Priority    *int       `json:"priority,omitempty"`
	CreatedAt   *Timestamp `json:"created_at,omitempty"`
	UpdatedAt   *Timestamp `json:"updated_at,omitempty"`
}

// CreateIssueFieldRequest represents the parameters to create an issue field.
type CreateIssueFieldRequest struct {
	Name        string  `json:"name"`                  // Name of the issue field. (Required.)
	Description *string `json:"description,omitempty"` // Description of the issue field. (Optional.)
	DataType    string  `json:"data_type"`             // Data type of the issue field. Can be one of "text", "date", "single_select", "multi_select", "number". (Required.)
	Visibility  *string `json:"visibility,omitempty"`  // Visibility of the issue field. Can be one of "restricted", "all". (Optional.)

	// Options are the options of the field. Required when DataType is "single_select" or "multi_select".
	Options []*IssueFieldOptionRequest `json:"options,omitempty"`
}

// UpdateIssueFieldRequest represents the parameters to update an issue field.
type UpdateIssueFieldRequest struct {
	Name        *string `json:"name,omitempty"`        // Name of the issue field. (Optional.)
	Description *string `json:"description,omitempty"` // Description of the issue field. (Optional.)
	Visibility  *string `json:"visibility,omitempty"`  // Visibility of the issue field. Can be one of "restricted", "all". (Optional.)

	// Options replaces all options of a "single_select" or "multi_select" field.
	// To keep an existing option, include it with its ID.
	// A nil slice leaves the options as they are; an empty one is sent as [].
	Options []*IssueFieldOptionRequest `json:"options,omitzero"`
}

// IssueFieldOptionRequest represents an option in a request to create or update an issue field.
type IssueFieldOptionRequest struct {
	ID          *int64  `json:"id,omitempty"`          // ID of the existing option to keep or change. Only for updates; leave it out for a new option. (Optional.)
	Name        string  `json:"name"`                  // Name of the option. (Required.)
	Description *string `json:"description,omitempty"` // Description of the option. (Optional.)
	Color       string  `json:"color"`                 // Color of the option. Can be one of "gray", "blue", "green", "yellow", "orange", "red", "pink", "purple". (Required.)
	Priority    int     `json:"priority"`              // Priority of the option for ordering. (Required.)
}

// ListIssueFields lists all issue fields for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#list-issue-fields-for-an-organization
//
//meta:operation GET /orgs/{org}/issue-fields
func (s *OrganizationsService) ListIssueFields(ctx context.Context, org string) ([]*IssueField, *Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields", org)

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

// CreateIssueField creates an issue field for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#create-issue-field-for-an-organization
//
//meta:operation POST /orgs/{org}/issue-fields
func (s *OrganizationsService) CreateIssueField(ctx context.Context, org string, body CreateIssueFieldRequest) (*IssueField, *Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields", org)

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

// UpdateIssueField updates an issue field for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#update-issue-field-for-an-organization
//
//meta:operation PATCH /orgs/{org}/issue-fields/{issue_field_id}
func (s *OrganizationsService) UpdateIssueField(ctx context.Context, org string, issueFieldID int64, body UpdateIssueFieldRequest) (*IssueField, *Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields/%v", org, issueFieldID)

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

// DeleteIssueField deletes an issue field for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#delete-issue-field-for-an-organization
//
//meta:operation DELETE /orgs/{org}/issue-fields/{issue_field_id}
func (s *OrganizationsService) DeleteIssueField(ctx context.Context, org string, issueFieldID int64) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields/%v", org, issueFieldID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
