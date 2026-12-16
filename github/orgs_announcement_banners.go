// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// AnnouncementBanner represents an announcement banner of an organization or enterprise.
type AnnouncementBanner struct {
	Announcement    *string    `json:"announcement,omitempty"`
	ExpiresAt       *Timestamp `json:"expires_at,omitempty"`
	UserDismissible *bool      `json:"user_dismissible,omitempty"`
}

// UpdateAnnouncementBannerRequest represents the request to set the announcement banner of an organization or enterprise.
type UpdateAnnouncementBannerRequest struct {
	// Announcement is the text of the banner, in GitHub Flavored Markdown.
	Announcement string `json:"announcement"`
	// ExpiresAt is when the banner expires. If it is nil, any existing
	// expiry is cleared, and the API rejects the request unless
	// UserDismissible is true.
	ExpiresAt *Timestamp `json:"expires_at,omitempty"`
	// UserDismissible controls whether users can dismiss the banner.
	// If it is nil, the existing value is kept.
	UserDismissible *bool `json:"user_dismissible,omitempty"`
}

// GetAnnouncementBanner gets the announcement banner of an organization.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/announcement-banners/organizations?apiVersion=2022-11-28#get-announcement-banner-for-organization
//
//meta:operation GET /orgs/{org}/announcement
func (s *OrganizationsService) GetAnnouncementBanner(ctx context.Context, org string) (*AnnouncementBanner, *Response, error) {
	u := fmt.Sprintf("orgs/%v/announcement", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var banner *AnnouncementBanner
	resp, err := s.client.Do(req, &banner)
	if err != nil {
		return nil, resp, err
	}

	return banner, resp, nil
}

// UpdateAnnouncementBanner sets the announcement banner of an organization.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/announcement-banners/organizations?apiVersion=2022-11-28#set-announcement-banner-for-organization
//
//meta:operation PATCH /orgs/{org}/announcement
func (s *OrganizationsService) UpdateAnnouncementBanner(ctx context.Context, org string, body UpdateAnnouncementBannerRequest) (*AnnouncementBanner, *Response, error) {
	u := fmt.Sprintf("orgs/%v/announcement", org)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var banner *AnnouncementBanner
	resp, err := s.client.Do(req, &banner)
	if err != nil {
		return nil, resp, err
	}

	return banner, resp, nil
}

// DeleteAnnouncementBanner removes the announcement banner of an organization.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/announcement-banners/organizations?apiVersion=2022-11-28#remove-announcement-banner-from-organization
//
//meta:operation DELETE /orgs/{org}/announcement
func (s *OrganizationsService) DeleteAnnouncementBanner(ctx context.Context, org string) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/announcement", org)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
