// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// CodeQLVariantAnalysis represents a run of a CodeQL query against one or more repositories.
type CodeQLVariantAnalysis struct {
	ID int64 `json:"id"`
	// ControllerRepo is the repository that runs the GitHub Actions workflows and stores the results.
	ControllerRepo *Repository `json:"controller_repo"`
	Actor          *User       `json:"actor"`
	// QueryLanguage is the language targeted by the CodeQL query.
	QueryLanguage string `json:"query_language"`
	// QueryPackURL is the download URL for the query pack.
	QueryPackURL string     `json:"query_pack_url"`
	CreatedAt    *Timestamp `json:"created_at,omitempty"`
	UpdatedAt    *Timestamp `json:"updated_at,omitempty"`
	// CompletedAt is nil if the variant analysis has not completed or this information is not available.
	CompletedAt *Timestamp `json:"completed_at,omitempty"`
	// Status is the status of the variant analysis. Possible values are: "in_progress", "succeeded", "failed", "cancelled".
	Status string `json:"status"`
	// ActionsWorkflowRunID is only available if the workflow run has started.
	ActionsWorkflowRunID *int64 `json:"actions_workflow_run_id,omitempty"`
	// FailureReason is only available if the variant analysis has failed. Possible values are:
	// "no_repos_queried", "actions_workflow_run_failed", "internal_error".
	FailureReason       *string                      `json:"failure_reason,omitempty"`
	ScannedRepositories []*CodeQLVariantAnalysisRepo `json:"scanned_repositories,omitempty"`
	// SkippedRepositories is only available to the user that initiated the variant analysis.
	SkippedRepositories *CodeQLVariantAnalysisSkippedRepos `json:"skipped_repositories,omitempty"`
}

// CodeQLVariantAnalysisRepo represents the analysis of a repository in a CodeQL variant analysis.
type CodeQLVariantAnalysisRepo struct {
	Repository *Repository `json:"repository"`
	// AnalysisStatus is the status of the analysis. Possible values are:
	// "pending", "in_progress", "succeeded", "failed", "canceled", "timed_out".
	AnalysisStatus string `json:"analysis_status"`
	// ResultCount is only available for successful analyses.
	ResultCount *int `json:"result_count,omitempty"`
	// ArtifactSizeInBytes is only available for successful analyses.
	ArtifactSizeInBytes *int64 `json:"artifact_size_in_bytes,omitempty"`
	// FailureMessage is only available if the analysis has failed.
	FailureMessage *string `json:"failure_message,omitempty"`

	// The following fields are only populated by GetCodeQLVariantAnalysisRepo for successful analyses.

	// DatabaseCommitSHA is the SHA of the commit the CodeQL database was built against.
	DatabaseCommitSHA    *string `json:"database_commit_sha,omitempty"`
	SourceLocationPrefix *string `json:"source_location_prefix,omitempty"`
	ArtifactURL          *string `json:"artifact_url,omitempty"`
}

// CodeQLVariantAnalysisSkippedRepos represents the repositories that were skipped by a CodeQL variant analysis,
// grouped by the reason.
type CodeQLVariantAnalysisSkippedRepos struct {
	AccessMismatchRepos *CodeQLVariantAnalysisSkippedRepoGroup  `json:"access_mismatch_repos"`
	NotFoundRepos       *CodeQLVariantAnalysisNotFoundRepoGroup `json:"not_found_repos"`
	NoCodeQLDBRepos     *CodeQLVariantAnalysisSkippedRepoGroup  `json:"no_codeql_db_repos"`
	OverLimitRepos      *CodeQLVariantAnalysisSkippedRepoGroup  `json:"over_limit_repos"`
}

// CodeQLVariantAnalysisSkippedRepoGroup represents the repositories that were skipped for the same reason.
type CodeQLVariantAnalysisSkippedRepoGroup struct {
	// RepositoryCount is the total number of repositories that were skipped for this reason.
	RepositoryCount int `json:"repository_count"`
	// Repositories may not include all repositories that were skipped.
	Repositories []*Repository `json:"repositories"`
}

// CodeQLVariantAnalysisNotFoundRepoGroup represents the repositories that were skipped because they were not found.
type CodeQLVariantAnalysisNotFoundRepoGroup struct {
	// RepositoryCount is the total number of repositories that were skipped for this reason.
	RepositoryCount int `json:"repository_count"`
	// RepositoryFullNames may not include all repositories that were skipped.
	RepositoryFullNames []string `json:"repository_full_names"`
}

// CreateCodeQLVariantAnalysisRequest represents a request to create a CodeQL variant analysis.
// Exactly one of Repositories, RepositoryLists, and RepositoryOwners must be set.
type CreateCodeQLVariantAnalysisRequest struct {
	// Language is the language targeted by the CodeQL query. Possible values are: "actions", "cpp", "csharp",
	// "go", "java", "javascript", "python", "ruby", "rust", "swift".
	Language string `json:"language"`
	// QueryPack is a Base64-encoded tarball containing a CodeQL query and all its dependencies.
	QueryPack string `json:"query_pack"`
	// Repositories is the full names of the repositories to run the query against, in the form "owner/repo-name".
	Repositories []string `json:"repositories,omitzero"`
	// RepositoryLists is the repository lists to run the query against. It can have at most one list.
	RepositoryLists []string `json:"repository_lists,omitzero"`
	// RepositoryOwners is the organizations or users whose repositories the query should be run against.
	// It can have at most one name.
	RepositoryOwners []string `json:"repository_owners,omitzero"`
}

// CreateCodeQLVariantAnalysis creates a CodeQL variant analysis, which runs a CodeQL query against one or more repositories.
// The owner and repo parameters specify the controller repository, which runs the GitHub Actions workflows
// and stores the results.
//
// GitHub API docs: https://docs.github.com/rest/code-scanning/code-scanning?apiVersion=2022-11-28#create-a-codeql-variant-analysis
//
//meta:operation POST /repos/{owner}/{repo}/code-scanning/codeql/variant-analyses
func (s *CodeScanningService) CreateCodeQLVariantAnalysis(ctx context.Context, owner, repo string, body CreateCodeQLVariantAnalysisRequest) (*CodeQLVariantAnalysis, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/code-scanning/codeql/variant-analyses", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var analysis *CodeQLVariantAnalysis
	resp, err := s.client.Do(req, &analysis)
	if err != nil {
		return nil, resp, err
	}

	return analysis, resp, nil
}

// GetCodeQLVariantAnalysis gets the summary of a CodeQL variant analysis.
//
// GitHub API docs: https://docs.github.com/rest/code-scanning/code-scanning?apiVersion=2022-11-28#get-the-summary-of-a-codeql-variant-analysis
//
//meta:operation GET /repos/{owner}/{repo}/code-scanning/codeql/variant-analyses/{codeql_variant_analysis_id}
func (s *CodeScanningService) GetCodeQLVariantAnalysis(ctx context.Context, owner, repo string, variantAnalysisID int64) (*CodeQLVariantAnalysis, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/code-scanning/codeql/variant-analyses/%v", owner, repo, variantAnalysisID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var analysis *CodeQLVariantAnalysis
	resp, err := s.client.Do(req, &analysis)
	if err != nil {
		return nil, resp, err
	}

	return analysis, resp, nil
}

// GetCodeQLVariantAnalysisRepo gets the analysis status of a repository in a CodeQL variant analysis.
// The owner and repo parameters specify the controller repository, and the repoOwner and repoName parameters
// specify the analyzed repository.
//
// GitHub API docs: https://docs.github.com/rest/code-scanning/code-scanning?apiVersion=2022-11-28#get-the-analysis-status-of-a-repository-in-a-codeql-variant-analysis
//
//meta:operation GET /repos/{owner}/{repo}/code-scanning/codeql/variant-analyses/{codeql_variant_analysis_id}/repos/{repo_owner}/{repo_name}
func (s *CodeScanningService) GetCodeQLVariantAnalysisRepo(ctx context.Context, owner, repo string, variantAnalysisID int64, repoOwner, repoName string) (*CodeQLVariantAnalysisRepo, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/code-scanning/codeql/variant-analyses/%v/repos/%v/%v", owner, repo, variantAnalysisID, repoOwner, repoName)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var analysisRepo *CodeQLVariantAnalysisRepo
	resp, err := s.client.Do(req, &analysisRepo)
	if err != nil {
		return nil, resp, err
	}

	return analysisRepo, resp, nil
}
