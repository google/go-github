// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
)

// TriggerDependabotVersionUpdateRequest specifies the parameters to the
// DependabotService.TriggerVersionUpdate method.
type TriggerDependabotVersionUpdateRequest struct {
	// PackageEcosystem is the entry's package-ecosystem in dependabot.yml,
	// for example "npm" or "github-actions".
	PackageEcosystem string `json:"package_ecosystem"`

	// Directory is a directory the entry covers, through its directory or directories.
	// Use "/" for the repository root.
	Directory string `json:"directory"`

	// TargetBranch is the entry's target-branch. Defaults to the repository's default branch.
	TargetBranch *string `json:"target_branch,omitempty"`
}

// DependabotUpdateJobError represents an error reported by a Dependabot version update job.
type DependabotUpdateJobError struct {
	Type    *string `json:"type,omitempty"`
	Message *string `json:"message,omitempty"`
}

func (e DependabotUpdateJobError) String() string {
	return Stringify(e)
}

// DependabotUpdateJob represents a Dependabot version update job.
type DependabotUpdateJob struct {
	JobID               *int64                      `json:"job_id,omitempty"`
	UpdateConfigID      *int64                      `json:"update_config_id,omitempty"`
	Status              *string                     `json:"status,omitempty"`
	FinishedAt          *Timestamp                  `json:"finished_at,omitempty"`
	Trigger             *string                     `json:"trigger,omitempty"`
	PackageEcosystem    *string                     `json:"package_ecosystem,omitempty"`
	Directories         []string                    `json:"directories,omitempty"`
	TargetBranch        *string                     `json:"target_branch,omitempty"`
	MultiEcosystemGroup *string                     `json:"multi_ecosystem_group,omitempty"`
	PullRequests        []int                       `json:"pull_requests,omitempty"`
	Errors              []*DependabotUpdateJobError `json:"errors,omitempty"`
	HTMLURL             *string                     `json:"html_url,omitempty"`
}

func (j DependabotUpdateJob) String() string {
	return Stringify(j)
}

// DependabotMultiEcosystemGroupUpdate represents the Dependabot version update jobs
// triggered for a multi-ecosystem group, one per member.
type DependabotMultiEcosystemGroupUpdate struct {
	MultiEcosystemGroup *string                `json:"multi_ecosystem_group,omitempty"`
	Jobs                []*DependabotUpdateJob `json:"jobs,omitempty"`
}

func (u DependabotMultiEcosystemGroupUpdate) String() string {
	return Stringify(u)
}

// TriggerVersionUpdate triggers a Dependabot version update job for a repository.
//
// This method might return an *AcceptedError and a status code of 202 when GitHub
// queues the job asynchronously. In this event, the DependabotUpdateJob value is
// still returned with details about the queued job.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/updates?apiVersion=2022-11-28#trigger-a-dependabot-version-update
//
//meta:operation POST /repos/{owner}/{repo}/dependabot/updates
func (s *DependabotService) TriggerVersionUpdate(ctx context.Context, owner, repo string, body TriggerDependabotVersionUpdateRequest) (*DependabotUpdateJob, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/updates", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var job *DependabotUpdateJob
	resp, err := s.client.Do(req, &job)
	if err != nil {
		if aerr, ok := errors.AsType[*AcceptedError](err); ok {
			if unmarshalErr := json.Unmarshal(aerr.Raw, &job); unmarshalErr != nil {
				return job, resp, unmarshalErr
			}

			return job, resp, err
		}
		return nil, resp, err
	}

	return job, resp, nil
}

// TriggerMultiEcosystemGroupUpdate triggers Dependabot version update jobs for a multi-ecosystem group.
//
// This method might return an *AcceptedError and a status code of 202 when GitHub
// queues the jobs asynchronously. In this event, the DependabotMultiEcosystemGroupUpdate
// value is still returned with details about the queued jobs.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/updates?apiVersion=2022-11-28#trigger-dependabot-version-updates-for-a-multi-ecosystem-group
//
//meta:operation POST /repos/{owner}/{repo}/dependabot/updates/multi-ecosystem-groups/{group_name}
func (s *DependabotService) TriggerMultiEcosystemGroupUpdate(ctx context.Context, owner, repo, groupName string) (*DependabotMultiEcosystemGroupUpdate, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/updates/multi-ecosystem-groups/%v", owner, repo, url.PathEscape(groupName))

	req, err := s.client.NewRequest(ctx, "POST", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var update *DependabotMultiEcosystemGroupUpdate
	resp, err := s.client.Do(req, &update)
	if err != nil {
		if aerr, ok := errors.AsType[*AcceptedError](err); ok {
			if unmarshalErr := json.Unmarshal(aerr.Raw, &update); unmarshalErr != nil {
				return update, resp, unmarshalErr
			}

			return update, resp, err
		}
		return nil, resp, err
	}

	return update, resp, nil
}

// GetUpdateJob gets a Dependabot version update job for a repository.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/updates?apiVersion=2022-11-28#get-a-dependabot-version-update-job
//
//meta:operation GET /repos/{owner}/{repo}/dependabot/updates/{update_job_id}
func (s *DependabotService) GetUpdateJob(ctx context.Context, owner, repo string, updateJobID int64) (*DependabotUpdateJob, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/updates/%v", owner, repo, updateJobID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var job *DependabotUpdateJob
	resp, err := s.client.Do(req, &job)
	if err != nil {
		return nil, resp, err
	}

	return job, resp, nil
}
