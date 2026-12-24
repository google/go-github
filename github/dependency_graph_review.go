// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
	"net/url"
)

// DependencyChange represents a dependency that was added or removed between two commits.
type DependencyChange struct {
	// ChangeType is the type of the change. Possible values are: "added", "removed".
	ChangeType string `json:"change_type"`
	// Manifest is the path of the manifest file that contains the dependency.
	Manifest            string  `json:"manifest"`
	Ecosystem           string  `json:"ecosystem"`
	Name                string  `json:"name"`
	Version             string  `json:"version"`
	PackageURL          *string `json:"package_url,omitempty"`
	License             *string `json:"license,omitempty"`
	SourceRepositoryURL *string `json:"source_repository_url,omitempty"`
	// Vulnerabilities is the known vulnerabilities of this version of the dependency.
	Vulnerabilities []*DependencyChangeVulnerability `json:"vulnerabilities"`
	// Scope is where the dependency is used. Possible values are: "unknown", "runtime", "development".
	Scope string `json:"scope"`
}

// DependencyChangeVulnerability represents a known vulnerability of a dependency that was added or removed.
type DependencyChangeVulnerability struct {
	Severity        string `json:"severity"`
	AdvisoryGHSAID  string `json:"advisory_ghsa_id"`
	AdvisorySummary string `json:"advisory_summary"`
	AdvisoryURL     string `json:"advisory_url"`
}

// CompareDependenciesOptions specifies the optional parameters to the
// DependencyGraphService.CompareDependencies method.
type CompareDependenciesOptions struct {
	// Name is the full path of a manifest file, relative to the root of the repository.
	Name string `url:"name,omitempty"`
}

// CompareDependencies gets the dependencies that were added and removed between two commits of a repository.
// The base and head can be any Git revisions, such as branch names or commit SHAs.
//
// GitHub API docs: https://docs.github.com/rest/dependency-graph/dependency-review?apiVersion=2022-11-28#get-a-diff-of-the-dependencies-between-commits
//
//meta:operation GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}
func (s *DependencyGraphService) CompareDependencies(ctx context.Context, owner, repo, base, head string, opts *CompareDependenciesOptions) ([]*DependencyChange, *Response, error) {
	escapedBase := url.QueryEscape(base)
	escapedHead := url.QueryEscape(head)

	u := fmt.Sprintf("repos/%v/%v/dependency-graph/compare/%v...%v", owner, repo, escapedBase, escapedHead)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var changes []*DependencyChange
	resp, err := s.client.Do(req, &changes)
	if err != nil {
		return nil, resp, err
	}

	return changes, resp, nil
}
