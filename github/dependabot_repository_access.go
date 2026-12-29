// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// DependabotRepositoryAccess represents the repositories that Dependabot can access
// when it updates the dependencies of other repositories.
type DependabotRepositoryAccess struct {
	// DefaultLevel is the access that Dependabot has by default.
	// Possible values are "public" and "internal".
	DefaultLevel *string `json:"default_level,omitempty"`

	// AccessibleRepositories are the repositories that Dependabot was given access to
	// in addition to those of the default level.
	AccessibleRepositories []*Repository `json:"accessible_repositories,omitempty"`
}

// UpdateDependabotRepositoryAccessRequest specifies the parameters to the UpdateOrgRepositoryAccess
// and UpdateEnterpriseRepositoryAccess methods.
type UpdateDependabotRepositoryAccessRequest struct {
	RepositoryIDsToAdd    []int64 `json:"repository_ids_to_add,omitempty"`
	RepositoryIDsToRemove []int64 `json:"repository_ids_to_remove,omitempty"`
}

// SetDependabotRepositoryAccessDefaultLevelRequest specifies the parameters to the
// SetOrgRepositoryAccessDefaultLevel and SetEnterpriseRepositoryAccessDefaultLevel methods.
type SetDependabotRepositoryAccessDefaultLevelRequest struct {
	// DefaultLevel is "public" for public repositories only, or "internal" for public and
	// internal ones. Other repositories need to be added one by one.
	DefaultLevel string `json:"default_level"`
}

// ListOrgRepositoryAccess lists the repositories that Dependabot can access when it updates dependencies in an organization.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#lists-the-repositories-dependabot-can-access-in-an-organization
//
//meta:operation GET /orgs/{org}/dependabot/repository-access
func (s *DependabotService) ListOrgRepositoryAccess(ctx context.Context, org string, opts *ListOptions) (*DependabotRepositoryAccess, *Response, error) {
	u := fmt.Sprintf("orgs/%v/dependabot/repository-access", org)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var access *DependabotRepositoryAccess
	resp, err := s.client.Do(req, &access)
	if err != nil {
		return nil, resp, err
	}

	return access, resp, nil
}

// UpdateOrgRepositoryAccess adds repositories to those that Dependabot can access in an organization, and removes others.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#updates-dependabots-repository-access-list-for-an-organization
//
//meta:operation PATCH /orgs/{org}/dependabot/repository-access
func (s *DependabotService) UpdateOrgRepositoryAccess(ctx context.Context, org string, body UpdateDependabotRepositoryAccessRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/dependabot/repository-access", org)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// SetOrgRepositoryAccessDefaultLevel sets the repositories that Dependabot can access by default in an organization.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#set-the-default-repository-access-level-for-dependabot
//
//meta:operation PUT /orgs/{org}/dependabot/repository-access/default-level
func (s *DependabotService) SetOrgRepositoryAccessDefaultLevel(ctx context.Context, org string, body SetDependabotRepositoryAccessDefaultLevelRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/dependabot/repository-access/default-level", org)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// ListEnterpriseRepositoryAccess lists the repositories that Dependabot can access when it updates dependencies in an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#lists-the-repositories-dependabot-can-access-in-an-enterprise
//
//meta:operation GET /enterprises/{enterprise}/dependabot/repository-access
func (s *DependabotService) ListEnterpriseRepositoryAccess(ctx context.Context, enterprise string, opts *ListOptions) (*DependabotRepositoryAccess, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/dependabot/repository-access", enterprise)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var access *DependabotRepositoryAccess
	resp, err := s.client.Do(req, &access)
	if err != nil {
		return nil, resp, err
	}

	return access, resp, nil
}

// UpdateEnterpriseRepositoryAccess adds repositories to those that Dependabot can access in an enterprise, and removes others.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#updates-dependabots-repository-access-list-for-an-enterprise
//
//meta:operation PATCH /enterprises/{enterprise}/dependabot/repository-access
func (s *DependabotService) UpdateEnterpriseRepositoryAccess(ctx context.Context, enterprise string, body UpdateDependabotRepositoryAccessRequest) (*Response, error) {
	u := fmt.Sprintf("enterprises/%v/dependabot/repository-access", enterprise)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// SetEnterpriseRepositoryAccessDefaultLevel sets the repositories that Dependabot can access by default in an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#set-the-default-repository-access-level-for-dependabot-in-an-enterprise
//
//meta:operation PUT /enterprises/{enterprise}/dependabot/repository-access/default-level
func (s *DependabotService) SetEnterpriseRepositoryAccessDefaultLevel(ctx context.Context, enterprise string, body SetDependabotRepositoryAccessDefaultLevelRequest) (*Response, error) {
	u := fmt.Sprintf("enterprises/%v/dependabot/repository-access/default-level", enterprise)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
