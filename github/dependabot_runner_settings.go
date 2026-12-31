// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// DependabotRunnerSettings represents the runner Dependabot uses for a repository.
type DependabotRunnerSettings struct {
	// RunnerType is "labeled" when Dependabot runs on labeled runners, and
	// "standard" otherwise.
	RunnerType string `json:"runner_type"`
	// RunnerLabels are the runner labels Dependabot uses. It is empty for
	// "standard".
	RunnerLabels []string `json:"runner_labels"`
	// RunnerGroup is the runner group Dependabot uses, or nil for no group.
	RunnerGroup *string `json:"runner_group"`
}

// UpdateDependabotRunnerSettingsRequest specifies the parameters to the
// DependabotService.UpdateRepoRunnerSettings method.
type UpdateDependabotRunnerSettingsRequest struct {
	// RunnerType is "labeled" for labeled runners, or "standard" for standard
	// GitHub-hosted runners.
	RunnerType string `json:"runner_type"`
	// RunnerLabels is required for "labeled" and must hold exactly one label.
	// It is not allowed for "standard".
	RunnerLabels []string `json:"runner_labels,omitzero"`
	// RunnerGroup is optional for "labeled" and not allowed for "standard".
	RunnerGroup *string `json:"runner_group,omitempty"`
}

// GetRepoRunnerSettings gets the runner Dependabot uses for a repository.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/runner-settings?apiVersion=2022-11-28#get-repository-dependabot-runner-settings
//
//meta:operation GET /repos/{owner}/{repo}/dependabot/runner-settings
func (s *DependabotService) GetRepoRunnerSettings(ctx context.Context, owner, repo string) (*DependabotRunnerSettings, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/runner-settings", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var settings *DependabotRunnerSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}

// UpdateRepoRunnerSettings sets the runner Dependabot uses for a repository.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/runner-settings?apiVersion=2022-11-28#set-repository-dependabot-runner-settings
//
//meta:operation PUT /repos/{owner}/{repo}/dependabot/runner-settings
func (s *DependabotService) UpdateRepoRunnerSettings(ctx context.Context, owner, repo string, body UpdateDependabotRunnerSettingsRequest) (*DependabotRunnerSettings, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/runner-settings", owner, repo)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, nil, err
	}

	var settings *DependabotRunnerSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}
