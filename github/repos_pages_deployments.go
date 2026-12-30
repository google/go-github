// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"encoding/json"
	"fmt"
)

// CreatePagesDeploymentRequest represents a request to create a GitHub Pages deployment.
// Either ArtifactID or ArtifactURL is required.
type CreatePagesDeploymentRequest struct {
	// ArtifactID is the ID of an artifact that contains the .zip or .tar of static assets to deploy.
	ArtifactID *int64 `json:"artifact_id,omitempty"`
	// ArtifactURL is the URL of an artifact that contains the .zip or .tar of static assets to deploy.
	ArtifactURL *string `json:"artifact_url,omitempty"`
	// Environment is the target environment for the deployment. The default is github-pages.
	Environment *string `json:"environment,omitempty"`
	// PagesBuildVersion is a unique string that represents the version of the build for the deployment.
	PagesBuildVersion string `json:"pages_build_version"`
	// OIDCToken is the OIDC token issued by GitHub Actions certifying the origin of the deployment.
	OIDCToken string `json:"oidc_token"`
}

// PagesDeployment represents a GitHub Pages deployment.
type PagesDeployment struct {
	// ID is the ID of the deployment. GitHub may return it as a JSON string or as a JSON number.
	ID         string  `json:"id"`
	StatusURL  string  `json:"status_url"`
	PageURL    string  `json:"page_url"`
	PreviewURL *string `json:"preview_url,omitempty"`
}

// UnmarshalJSON implements the json.Unmarshaler interface.
// It accepts an ID that is either a JSON string or a JSON number.
func (p *PagesDeployment) UnmarshalJSON(data []byte) error {
	type alias PagesDeployment
	aux := struct {
		ID json.RawMessage `json:"id"`
		*alias
	}{alias: (*alias)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	switch {
	case len(aux.ID) == 0:
		return nil
	case aux.ID[0] == '"':
		return json.Unmarshal(aux.ID, &p.ID)
	default:
		var id json.Number
		if err := json.Unmarshal(aux.ID, &id); err != nil {
			return err
		}
		p.ID = id.String()
		return nil
	}
}

// PagesDeploymentStatus represents the status of a GitHub Pages deployment.
type PagesDeploymentStatus struct {
	// Status is the current status of the deployment. Possible values are: deployment_in_progress, syncing_files,
	// finished_file_sync, updating_pages, purging_cdn, deployment_cancelled, deployment_failed,
	// deployment_content_failed, deployment_attempt_error, deployment_lost, succeed.
	Status *string `json:"status,omitempty"`
}

// CreatePagesDeployment creates a GitHub Pages deployment for a repository.
//
// GitHub API docs: https://docs.github.com/rest/pages/pages?apiVersion=2022-11-28#create-a-github-pages-deployment
//
//meta:operation POST /repos/{owner}/{repo}/pages/deployments
func (s *RepositoriesService) CreatePagesDeployment(ctx context.Context, owner, repo string, body CreatePagesDeploymentRequest) (*PagesDeployment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pages/deployments", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var deployment *PagesDeployment
	resp, err := s.client.Do(req, &deployment)
	if err != nil {
		return nil, resp, err
	}

	return deployment, resp, nil
}

// GetPagesDeploymentStatus gets the current status of a GitHub Pages deployment.
// The deploymentID is the ID of the deployment or its commit SHA.
//
// GitHub API docs: https://docs.github.com/rest/pages/pages?apiVersion=2022-11-28#get-the-status-of-a-github-pages-deployment
//
//meta:operation GET /repos/{owner}/{repo}/pages/deployments/{pages_deployment_id}
func (s *RepositoriesService) GetPagesDeploymentStatus(ctx context.Context, owner, repo, deploymentID string) (*PagesDeploymentStatus, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pages/deployments/%v", owner, repo, deploymentID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var status *PagesDeploymentStatus
	resp, err := s.client.Do(req, &status)
	if err != nil {
		return nil, resp, err
	}

	return status, resp, nil
}

// CancelPagesDeployment cancels a GitHub Pages deployment.
// The deploymentID is the ID of the deployment or its commit SHA.
//
// GitHub API docs: https://docs.github.com/rest/pages/pages?apiVersion=2022-11-28#cancel-a-github-pages-deployment
//
//meta:operation POST /repos/{owner}/{repo}/pages/deployments/{pages_deployment_id}/cancel
func (s *RepositoriesService) CancelPagesDeployment(ctx context.Context, owner, repo, deploymentID string) (*Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pages/deployments/%v/cancel", owner, repo, deploymentID)

	req, err := s.client.NewRequest(ctx, "POST", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
