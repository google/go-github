// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// GetAnnouncementBanner gets the announcement banner of an enterprise.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/announcement-banners/enterprises?apiVersion=2022-11-28#get-announcement-banner-for-enterprise
//
//meta:operation GET /enterprises/{enterprise}/announcement
func (s *EnterpriseService) GetAnnouncementBanner(ctx context.Context, enterprise string) (*AnnouncementBanner, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/announcement", enterprise)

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

// UpdateAnnouncementBanner sets the announcement banner of an enterprise.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/announcement-banners/enterprises?apiVersion=2022-11-28#set-announcement-banner-for-enterprise
//
//meta:operation PATCH /enterprises/{enterprise}/announcement
func (s *EnterpriseService) UpdateAnnouncementBanner(ctx context.Context, enterprise string, body UpdateAnnouncementBannerRequest) (*AnnouncementBanner, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/announcement", enterprise)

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

// DeleteAnnouncementBanner removes the announcement banner of an enterprise.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/announcement-banners/enterprises?apiVersion=2022-11-28#remove-announcement-banner-from-enterprise
//
//meta:operation DELETE /enterprises/{enterprise}/announcement
func (s *EnterpriseService) DeleteAnnouncementBanner(ctx context.Context, enterprise string) (*Response, error) {
	u := fmt.Sprintf("enterprises/%v/announcement", enterprise)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
