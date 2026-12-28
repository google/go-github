// Copyright 2023 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// SecurityAdvisoriesService handles communication with the security advisories
// related methods of the GitHub API.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories?apiVersion=2022-11-28
type SecurityAdvisoriesService service

// SecurityAdvisorySubmission represents the Security Advisory Submission.
type SecurityAdvisorySubmission struct {
	// Accepted represents whether a private vulnerability report was accepted by the repository's administrators.
	Accepted *bool `json:"accepted,omitempty"`
}

// RepoAdvisoryCredit represents the credit object for a repository Security Advisory.
type RepoAdvisoryCredit struct {
	Login *string `json:"login,omitempty"`
	Type  *string `json:"type,omitempty"`
}

// RepoAdvisoryCreditDetailed represents a credit given to a user for a repository Security Advisory.
type RepoAdvisoryCreditDetailed struct {
	User  *User   `json:"user,omitempty"`
	Type  *string `json:"type,omitempty"`
	State *string `json:"state,omitempty"`
}

// ListRepositorySecurityAdvisoriesOptions specifies the optional parameters to list the repository security advisories.
type ListRepositorySecurityAdvisoriesOptions struct {
	ListCursorOptions

	// Direction in which to sort advisories. Possible values are: asc, desc.
	// Default is "asc".
	Direction string `url:"direction,omitempty"`

	// Sort specifies how to sort advisories. Possible values are: created, updated,
	// and published. Default value is "created".
	Sort string `url:"sort,omitempty"`

	// State filters advisories based on their state. Possible values are: triage, draft, published, closed.
	State string `url:"state,omitempty"`
}

// ListGlobalSecurityAdvisoriesOptions specifies the optional parameters to list the global security advisories.
type ListGlobalSecurityAdvisoriesOptions struct {
	ListCursorOptions

	// If specified, only advisories with this GHSA (GitHub Security Advisory) identifier will be returned.
	GHSAID *string `url:"ghsa_id,omitempty"`

	// If specified, only advisories of this type will be returned.
	// By default, a request with no other parameters defined will only return reviewed advisories that are not malware.
	// Default: reviewed
	// Can be one of: reviewed, malware, unreviewed
	Type *string `url:"type,omitempty"`

	// If specified, only advisories with this CVE (Common Vulnerabilities and Exposures) identifier will be returned.
	CVEID *string `url:"cve_id,omitempty"`

	// If specified, only advisories for these ecosystems will be returned.
	// Can be one of: actions, composer, erlang, go, maven, npm, nuget, other, pip, pub, rubygems, rust
	Ecosystem *string `url:"ecosystem,omitempty"`

	// If specified, only advisories with these severities will be returned.
	// Can be one of: unknown, low, medium, high, critical
	Severity *string `url:"severity,omitempty"`

	// If specified, only advisories with these Common Weakness Enumerations (CWEs) will be returned.
	// Example: cwes=79,284,22 or cwes[]=79&cwes[]=284&cwes[]=22
	CWEs []string `url:"cwes,omitempty,comma"`

	// Whether to only return advisories that have been withdrawn.
	IsWithdrawn *bool `url:"is_withdrawn,omitempty"`

	// If specified, only return advisories that affect any of package or package@version.
	// A maximum of 1000 packages can be specified. If the query parameter causes
	// the URL to exceed the maximum URL length supported by your client, you must specify fewer packages.
	// Example: affects=package1,package2@1.0.0,package3@^2.0.0 or affects[]=package1&affects[]=package2@1.0.0
	Affects *string `url:"affects,omitempty"`

	// If specified, only return advisories that were published on a date or date range.
	Published *string `url:"published,omitempty"`

	// If specified, only return advisories that were updated on a date or date range.
	Updated *string `url:"updated,omitempty"`

	// If specified, only show advisories that were updated or published on a date or date range.
	Modified *string `url:"modified,omitempty"`

	// If specified, only advisories with exactly this EPSS (Exploit Prediction Scoring System)
	// percentage will be returned. Example: 0.00774
	EPSSPercentage string `url:"epss_percentage,omitempty"`

	// If specified, only advisories with exactly this EPSS percentile will be returned.
	// Example: 0.99999
	EPSSPercentile string `url:"epss_percentile,omitempty"`

	// Direction in which to sort advisories. Possible values are: asc, desc.
	// Default is "desc".
	Direction string `url:"direction,omitempty"`

	// Sort specifies how to sort advisories. Possible values are: updated, published,
	// epss_percentage, and epss_percentile. Default value is "published".
	Sort string `url:"sort,omitempty"`
}

// GlobalSecurityAdvisory represents the global security advisory object response.
type GlobalSecurityAdvisory struct {
	SecurityAdvisory
	ID                    *int64                         `json:"id,omitempty"`
	RepositoryAdvisoryURL *string                        `json:"repository_advisory_url,omitempty"`
	Type                  *string                        `json:"type,omitempty"`
	SourceCodeLocation    *string                        `json:"source_code_location,omitempty"`
	References            []string                       `json:"references,omitempty"`
	Vulnerabilities       []*GlobalSecurityVulnerability `json:"vulnerabilities,omitempty"`
	GithubReviewedAt      *Timestamp                     `json:"github_reviewed_at,omitempty"`
	NVDPublishedAt        *Timestamp                     `json:"nvd_published_at,omitempty"`
	Credits               []*Credit                      `json:"credits,omitempty"`
	EPSS                  *AdvisoryEPSS                  `json:"epss,omitempty"`
}

// GlobalSecurityVulnerability represents a vulnerability for a global security advisory.
type GlobalSecurityVulnerability struct {
	Package                *VulnerabilityPackage `json:"package,omitempty"`
	FirstPatchedVersion    *string               `json:"first_patched_version,omitempty"`
	VulnerableVersionRange *string               `json:"vulnerable_version_range,omitempty"`
	VulnerableFunctions    []string              `json:"vulnerable_functions,omitempty"`
}

// Credit represents the credit object for a global security advisory.
type Credit struct {
	User *User   `json:"user,omitempty"`
	Type *string `json:"type,omitempty"`
}

// RequestCVE requests a Common Vulnerabilities and Exposures (CVE) for a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#request-a-cve-for-a-repository-security-advisory
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/{ghsa_id}/cve
func (s *SecurityAdvisoriesService) RequestCVE(ctx context.Context, owner, repo, ghsaID string) (*Response, error) {
	url := fmt.Sprintf("repos/%v/%v/security-advisories/%v/cve", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "POST", url, nil)
	if err != nil {
		return nil, err
	}

	return s.client.doAccepted(req, nil)
}

// CreateTemporaryPrivateFork creates a temporary private fork to collaborate on fixing a security vulnerability in your repository.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#create-a-temporary-private-fork
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/{ghsa_id}/forks
func (s *SecurityAdvisoriesService) CreateTemporaryPrivateFork(ctx context.Context, owner, repo, ghsaID string) (*Repository, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/security-advisories/%v/forks", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "POST", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var fork *Repository
	resp, err := s.client.Do(req, &fork)
	if err != nil {
		if aerr, ok := errors.AsType[*AcceptedError](err); ok {
			if err := json.Unmarshal(aerr.Raw, &fork); err != nil {
				return fork, resp, err
			}

			return fork, resp, err
		}
		return nil, resp, err
	}

	return fork, resp, nil
}

// ListRepositorySecurityAdvisoriesForOrg lists the repository security advisories for an organization.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#list-repository-security-advisories-for-an-organization
//
//meta:operation GET /orgs/{org}/security-advisories
func (s *SecurityAdvisoriesService) ListRepositorySecurityAdvisoriesForOrg(ctx context.Context, org string, opts *ListRepositorySecurityAdvisoriesOptions) ([]*SecurityAdvisory, *Response, error) {
	url := fmt.Sprintf("orgs/%v/security-advisories", org)
	url, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisories []*SecurityAdvisory
	resp, err := s.client.Do(req, &advisories)
	if err != nil {
		return nil, resp, err
	}

	return advisories, resp, nil
}

// ListRepositorySecurityAdvisories lists the security advisories in a repository.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#list-repository-security-advisories
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories
func (s *SecurityAdvisoriesService) ListRepositorySecurityAdvisories(ctx context.Context, owner, repo string, opts *ListRepositorySecurityAdvisoriesOptions) ([]*SecurityAdvisory, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/security-advisories", owner, repo)
	url, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisories []*SecurityAdvisory
	resp, err := s.client.Do(req, &advisories)
	if err != nil {
		return nil, resp, err
	}

	return advisories, resp, nil
}

// RepoAdvisoryPackageRequest specifies the package of a RepoAdvisoryVulnerabilityRequest.
type RepoAdvisoryPackageRequest struct {
	// Ecosystem of the package. Possible values are: "rubygems", "npm", "pip", "maven", "nuget",
	// "composer", "go", "rust", "erlang", "actions", "pub", "other", "swift".
	Ecosystem string `json:"ecosystem"`
	// Name is the unique package name within its ecosystem.
	Name *string `json:"name,omitempty"`
}

// RepoAdvisoryVulnerabilityRequest specifies a product, and its versions, that a repository
// security advisory affects.
type RepoAdvisoryVulnerabilityRequest struct {
	// Package is the affected package.
	Package RepoAdvisoryPackageRequest `json:"package"`
	// VulnerableVersionRange is the range of the package versions affected by the vulnerability.
	VulnerableVersionRange *string `json:"vulnerable_version_range,omitempty"`
	// PatchedVersions are the package versions that resolve the vulnerability.
	PatchedVersions *string `json:"patched_versions,omitempty"`
	// VulnerableFunctions are the functions in the package that are affected.
	VulnerableFunctions []string `json:"vulnerable_functions,omitempty"`
}

// RepoAdvisoryCreditRequest specifies a user who receives credit for a repository security advisory.
type RepoAdvisoryCreditRequest struct {
	// Login is the username of the user credited.
	Login string `json:"login"`
	// Type of credit the user is receiving. Possible values are: "analyst", "finder", "reporter",
	// "coordinator", "remediation_developer", "remediation_reviewer", "remediation_verifier",
	// "tool", "sponsor", "other".
	Type string `json:"type"`
}

// CreateRepositorySecurityAdvisoryRequest specifies the parameters to the
// CreateRepositorySecurityAdvisory method.
type CreateRepositorySecurityAdvisoryRequest struct {
	// Summary is a short summary of the advisory.
	Summary string `json:"summary"`
	// Description is a detailed description of what the advisory impacts.
	Description string `json:"description"`
	// CVEID is the Common Vulnerabilities and Exposures (CVE) identifier.
	CVEID *string `json:"cve_id,omitempty"`
	// Vulnerabilities are the products that the advisory affects.
	Vulnerabilities []*RepoAdvisoryVulnerabilityRequest `json:"vulnerabilities"`
	// CWEIDs are the Common Weakness Enumeration (CWE) identifiers.
	CWEIDs []string `json:"cwe_ids,omitempty"`
	// Credits are the users who receive credit for their part in the advisory.
	Credits []*RepoAdvisoryCreditRequest `json:"credits,omitempty"`
	// Severity of the advisory. Possible values are: "critical", "high", "medium", "low".
	// Set either Severity or CVSSVectorString, not both.
	Severity *string `json:"severity,omitempty"`
	// CVSSVectorString is the CVSS vector that the severity is calculated from.
	CVSSVectorString *string `json:"cvss_vector_string,omitempty"`
	// StartPrivateFork creates a temporary private fork to collaborate on a fix.
	StartPrivateFork *bool `json:"start_private_fork,omitempty"`
}

// CreateRepositorySecurityAdvisory creates a draft security advisory for a repository.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#create-a-repository-security-advisory
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories
func (s *SecurityAdvisoriesService) CreateRepositorySecurityAdvisory(ctx context.Context, owner, repo string, body CreateRepositorySecurityAdvisoryRequest) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// CreatePrivateVulnerabilityReportRequest specifies the parameters to the
// CreatePrivateVulnerabilityReport method.
type CreatePrivateVulnerabilityReportRequest struct {
	// Summary is a short summary of the vulnerability.
	Summary string `json:"summary"`
	// Description is a detailed description of what the vulnerability impacts.
	Description string `json:"description"`
	// Vulnerabilities are the products that the vulnerability affects.
	Vulnerabilities []*RepoAdvisoryVulnerabilityRequest `json:"vulnerabilities,omitempty"`
	// CWEIDs are the Common Weakness Enumeration (CWE) identifiers.
	CWEIDs []string `json:"cwe_ids,omitempty"`
	// Severity of the vulnerability. Possible values are: "critical", "high", "medium", "low".
	// Set either Severity or CVSSVectorString, not both.
	Severity *string `json:"severity,omitempty"`
	// CVSSVectorString is the CVSS vector that the severity is calculated from.
	CVSSVectorString *string `json:"cvss_vector_string,omitempty"`
	// StartPrivateFork creates a temporary private fork to collaborate on a fix.
	// It has no effect without permission to create one.
	StartPrivateFork *bool `json:"start_private_fork,omitempty"`
}

// CreatePrivateVulnerabilityReport reports a security vulnerability to the maintainers of a repository.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#privately-report-a-security-vulnerability
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/reports
func (s *SecurityAdvisoriesService) CreatePrivateVulnerabilityReport(ctx context.Context, owner, repo string, body CreatePrivateVulnerabilityReportRequest) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/reports", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// GetRepositorySecurityAdvisory gets a security advisory of a repository.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#get-a-repository-security-advisory
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}
func (s *SecurityAdvisoriesService) GetRepositorySecurityAdvisory(ctx context.Context, owner, repo, ghsaID string) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// UpdateRepositorySecurityAdvisoryRequest specifies the parameters to the
// UpdateRepositorySecurityAdvisory method. Nil fields are left unchanged, and
// each list replaces the current one, so an empty list clears it.
type UpdateRepositorySecurityAdvisoryRequest struct {
	// Summary is a short summary of the advisory.
	Summary *string `json:"summary,omitempty"`
	// Description is a detailed description of what the advisory impacts.
	Description *string `json:"description,omitempty"`
	// CVEID is the Common Vulnerabilities and Exposures (CVE) identifier.
	CVEID *string `json:"cve_id,omitempty"`
	// Vulnerabilities are the products that the advisory affects.
	Vulnerabilities []*RepoAdvisoryVulnerabilityRequest `json:"vulnerabilities,omitzero"`
	// CWEIDs are the Common Weakness Enumeration (CWE) identifiers.
	CWEIDs []string `json:"cwe_ids,omitzero"`
	// Credits are the users who receive credit for their part in the advisory.
	Credits []*RepoAdvisoryCreditRequest `json:"credits,omitzero"`
	// Severity of the advisory. Possible values are: "critical", "high", "medium", "low".
	// Set either Severity or CVSSVectorString, not both.
	Severity *string `json:"severity,omitempty"`
	// CVSSVectorString is the CVSS vector that the severity is calculated from.
	CVSSVectorString *string `json:"cvss_vector_string,omitempty"`
	// State of the advisory. Possible values are: "published", "closed", "draft".
	State *string `json:"state,omitempty"`
	// CollaboratingUsers are the usernames of users with write access to the advisory.
	CollaboratingUsers []string `json:"collaborating_users,omitzero"`
	// CollaboratingTeams are the slugs of teams with write access to the advisory.
	CollaboratingTeams []string `json:"collaborating_teams,omitzero"`
}

// UpdateRepositorySecurityAdvisory updates a security advisory of a repository.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#update-a-repository-security-advisory
//
//meta:operation PATCH /repos/{owner}/{repo}/security-advisories/{ghsa_id}
func (s *SecurityAdvisoriesService) UpdateRepositorySecurityAdvisory(ctx context.Context, owner, repo, ghsaID string, body UpdateRepositorySecurityAdvisoryRequest) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// ListGlobalSecurityAdvisories lists all global security advisories.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/global-advisories?apiVersion=2022-11-28#list-global-security-advisories
//
//meta:operation GET /advisories
func (s *SecurityAdvisoriesService) ListGlobalSecurityAdvisories(ctx context.Context, opts *ListGlobalSecurityAdvisoriesOptions) ([]*GlobalSecurityAdvisory, *Response, error) {
	url := "advisories"
	url, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisories []*GlobalSecurityAdvisory
	resp, err := s.client.Do(req, &advisories)
	if err != nil {
		return nil, resp, err
	}

	return advisories, resp, nil
}

// GetGlobalSecurityAdvisories gets a global security advisory using its GitHub Security Advisory (GHSA) identifier.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/global-advisories?apiVersion=2022-11-28#get-a-global-security-advisory
//
//meta:operation GET /advisories/{ghsa_id}
func (s *SecurityAdvisoriesService) GetGlobalSecurityAdvisories(ctx context.Context, ghsaID string) (*GlobalSecurityAdvisory, *Response, error) {
	url := fmt.Sprintf("advisories/%v", ghsaID)
	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisory *GlobalSecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}
