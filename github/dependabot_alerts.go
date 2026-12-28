// Copyright 2022 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// Dependency represents the vulnerable dependency.
type Dependency struct {
	Package      *VulnerabilityPackage `json:"package,omitempty"`
	ManifestPath *string               `json:"manifest_path,omitempty"`
	Scope        *string               `json:"scope,omitempty"`
}

// AdvisoryCVSS represents the advisory pertaining to the Common Vulnerability Scoring System.
type AdvisoryCVSS struct {
	Score        *float64 `json:"score,omitempty"`
	VectorString *string  `json:"vector_string,omitempty"`
}

// AdvisoryCVSSSeverities represents the advisory pertaining to the Common Vulnerability Scoring System
// for each supported CVSS version.
type AdvisoryCVSSSeverities struct {
	CVSSV3 *AdvisoryCVSS `json:"cvss_v3,omitempty"`
	CVSSV4 *AdvisoryCVSS `json:"cvss_v4,omitempty"`
}

// AdvisoryCWEs represent the advisory pertaining to Common Weakness Enumeration.
type AdvisoryCWEs struct {
	CWEID *string `json:"cwe_id,omitempty"`
	Name  *string `json:"name,omitempty"`
}

// AdvisoryEPSS represents the advisory pertaining to the Exploit Prediction Scoring System.
//
// For more information, see:
// https://github.blog/changelog/2024-10-10-epss-scores-in-the-github-advisory-database/
type AdvisoryEPSS struct {
	Percentage float64 `json:"percentage"`
	Percentile float64 `json:"percentile"`
}

// DependabotSecurityAdvisory represents the GitHub Security Advisory.
type DependabotSecurityAdvisory struct {
	GHSAID          *string                  `json:"ghsa_id,omitempty"`
	CVEID           *string                  `json:"cve_id,omitempty"`
	Summary         *string                  `json:"summary,omitempty"`
	Description     *string                  `json:"description,omitempty"`
	Vulnerabilities []*AdvisoryVulnerability `json:"vulnerabilities,omitempty"`
	Severity        *string                  `json:"severity,omitempty"`
	Classification  *string                  `json:"classification,omitempty"`
	CVSS            *AdvisoryCVSS            `json:"cvss,omitempty"` // Deprecated: GitHub REST API version 2026-03-10 removes the CVSS field. Use CVSSSeverities instead.
	CVSSSeverities  *AdvisoryCVSSSeverities  `json:"cvss_severities,omitempty"`
	CWEs            []*AdvisoryCWEs          `json:"cwes,omitempty"`
	EPSS            *AdvisoryEPSS            `json:"epss,omitempty"`
	Identifiers     []*AdvisoryIdentifier    `json:"identifiers,omitempty"`
	References      []*AdvisoryReference     `json:"references,omitempty"`
	PublishedAt     *Timestamp               `json:"published_at,omitempty"`
	UpdatedAt       *Timestamp               `json:"updated_at,omitempty"`
	WithdrawnAt     *Timestamp               `json:"withdrawn_at,omitempty"`
}

// DependabotAlert represents a Dependabot alert.
type DependabotAlert struct {
	Number                *int                             `json:"number,omitempty"`
	State                 *string                          `json:"state,omitempty"`
	Dependency            *Dependency                      `json:"dependency,omitempty"`
	SecurityAdvisory      *DependabotSecurityAdvisory      `json:"security_advisory,omitempty"`
	SecurityVulnerability *AdvisoryVulnerability           `json:"security_vulnerability,omitempty"`
	URL                   *string                          `json:"url,omitempty"`
	HTMLURL               *string                          `json:"html_url,omitempty"`
	CreatedAt             *Timestamp                       `json:"created_at,omitempty"`
	UpdatedAt             *Timestamp                       `json:"updated_at,omitempty"`
	DismissedAt           *Timestamp                       `json:"dismissed_at,omitempty"`
	DismissedBy           *User                            `json:"dismissed_by,omitempty"`
	DismissedReason       *string                          `json:"dismissed_reason,omitempty"`
	DismissedComment      *string                          `json:"dismissed_comment,omitempty"`
	FixedAt               *Timestamp                       `json:"fixed_at,omitempty"`
	AutoDismissedAt       *Timestamp                       `json:"auto_dismissed_at,omitempty"`
	Assignees             []*User                          `json:"assignees,omitempty"`
	DismissalRequest      *DependabotAlertDismissalRequest `json:"dismissal_request,omitempty"`
	Reachability          *DependabotAlertReachability     `json:"reachability,omitempty"`
	// The repository is always empty for events
	Repository *Repository `json:"repository,omitempty"`
}

// DependabotAlertDismissalRequest represents a request to dismiss a Dependabot alert.
type DependabotAlertDismissalRequest struct {
	ID        *int64     `json:"id,omitempty"`
	Status    *string    `json:"status,omitempty"`
	Requester *User      `json:"requester,omitempty"`
	CreatedAt *Timestamp `json:"created_at,omitempty"`
	URL       *string    `json:"url,omitempty"`
}

// DependabotAlertReachability represents whether a vulnerable function is reachable from the repository's code.
type DependabotAlertReachability struct {
	Verdict string  `json:"verdict"`
	Reason  *string `json:"reason,omitempty"`
}

// UpdateDependabotAlertRequest represents a request to update a Dependabot alert.
type UpdateDependabotAlertRequest struct {
	// The state of the Dependabot alert. A dismissed_reason must be provided when setting the state to dismissed.
	// Either State or Assignees must be provided.
	State *string `json:"state,omitempty"`
	// Required when state is dismissed. A reason for dismissing the alert.
	// Can be one of: fix_started, inaccurate, no_bandwidth, not_used, tolerable_risk
	DismissedReason *string `json:"dismissed_reason,omitempty"`
	// An optional comment associated with dismissing the alert.
	DismissedComment *string `json:"dismissed_comment,omitempty"`
	// Usernames to assign to the alert, replacing the current assignees.
	// Either State or Assignees must be provided. An empty slice removes all assignees.
	Assignees []string `json:"assignees,omitzero"`
	// Parameters for AI agent assignment. Only used when an agent bot login is included in Assignees.
	AgentAssignment *DependabotAlertAgentAssignment `json:"agent_assignment,omitempty"`
}

// DependabotAlertAgentAssignment represents the parameters for assigning an AI agent to a Dependabot alert.
type DependabotAlertAgentAssignment struct {
	CustomInstructions *string `json:"custom_instructions,omitempty"`
	CustomAgent        *string `json:"custom_agent,omitempty"`
	Model              *string `json:"model,omitempty"`
}

// ListAlertsOptions specifies the optional parameters to the DependabotService.ListRepoAlerts,
// DependabotService.ListOrgAlerts and DependabotService.ListEnterpriseAlerts methods.
type ListAlertsOptions struct {
	Classification string  `url:"classification,omitempty"`
	State          *string `url:"state,omitempty"`
	Severity       *string `url:"severity,omitempty"`
	Ecosystem      *string `url:"ecosystem,omitempty"`
	Package        *string `url:"package,omitempty"`
	EPSSPercentage string  `url:"epss_percentage,omitempty"`
	// Has supports "patch" and, for organizations, "deployment".
	Has          []string `url:"has,omitempty"`
	Assignee     string   `url:"assignee,omitempty"`
	Scope        *string  `url:"scope,omitempty"`
	Relationship string   `url:"relationship,omitempty"`
	Sort         *string  `url:"sort,omitempty"`
	Direction    *string  `url:"direction,omitempty"`

	ListOptions
	ListCursorOptions
}

func (s *DependabotService) listAlerts(ctx context.Context, url string, opts *ListAlertsOptions) ([]*DependabotAlert, *Response, error) {
	u, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var alerts []*DependabotAlert
	resp, err := s.client.Do(req, &alerts)
	if err != nil {
		return nil, resp, err
	}

	return alerts, resp, nil
}

// ListRepoAlerts lists all Dependabot alerts of a repository.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/alerts?apiVersion=2022-11-28#list-dependabot-alerts-for-a-repository
//
//meta:operation GET /repos/{owner}/{repo}/dependabot/alerts
func (s *DependabotService) ListRepoAlerts(ctx context.Context, owner, repo string, opts *ListAlertsOptions) ([]*DependabotAlert, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/dependabot/alerts", owner, repo)
	return s.listAlerts(ctx, url, opts)
}

// ListOrgAlerts lists all Dependabot alerts of an organization.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/alerts?apiVersion=2022-11-28#list-dependabot-alerts-for-an-organization
//
//meta:operation GET /orgs/{org}/dependabot/alerts
func (s *DependabotService) ListOrgAlerts(ctx context.Context, org string, opts *ListAlertsOptions) ([]*DependabotAlert, *Response, error) {
	url := fmt.Sprintf("orgs/%v/dependabot/alerts", org)
	return s.listAlerts(ctx, url, opts)
}

// ListEnterpriseAlerts lists the Dependabot alerts of the repositories that are owned by an enterprise.
// Alerts are only returned for organizations where the authenticated user is an owner or a security manager.
//
// This endpoint only supports cursor-based pagination, so use ListCursorOptions of opts instead of ListOptions.Page.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/alerts?apiVersion=2022-11-28#list-dependabot-alerts-for-an-enterprise
//
//meta:operation GET /enterprises/{enterprise}/dependabot/alerts
func (s *DependabotService) ListEnterpriseAlerts(ctx context.Context, enterprise string, opts *ListAlertsOptions) ([]*DependabotAlert, *Response, error) {
	url := fmt.Sprintf("enterprises/%v/dependabot/alerts", enterprise)
	return s.listAlerts(ctx, url, opts)
}

// GetRepoAlert gets a single repository Dependabot alert.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/alerts?apiVersion=2022-11-28#get-a-dependabot-alert
//
//meta:operation GET /repos/{owner}/{repo}/dependabot/alerts/{alert_number}
func (s *DependabotService) GetRepoAlert(ctx context.Context, owner, repo string, number int) (*DependabotAlert, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/dependabot/alerts/%v", owner, repo, number)
	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var alert *DependabotAlert
	resp, err := s.client.Do(req, &alert)
	if err != nil {
		return nil, resp, err
	}

	return alert, resp, nil
}

// UpdateAlert updates a Dependabot alert.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/alerts?apiVersion=2022-11-28#update-a-dependabot-alert
//
//meta:operation PATCH /repos/{owner}/{repo}/dependabot/alerts/{alert_number}
func (s *DependabotService) UpdateAlert(ctx context.Context, owner, repo string, number int, body UpdateDependabotAlertRequest) (*DependabotAlert, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/dependabot/alerts/%v", owner, repo, number)
	req, err := s.client.NewRequest(ctx, "PATCH", url, body)
	if err != nil {
		return nil, nil, err
	}

	var alert *DependabotAlert
	resp, err := s.client.Do(req, &alert)
	if err != nil {
		return nil, resp, err
	}

	return alert, resp, nil
}
