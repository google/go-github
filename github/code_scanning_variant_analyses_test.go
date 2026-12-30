// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCodeScanningService_CreateCodeQLVariantAnalysis(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := CreateCodeQLVariantAnalysisRequest{
		Language:     "go",
		QueryPack:    "cGFjaw==",
		Repositories: []string{"o/a", "o/b"},
	}

	mux.HandleFunc("/repos/o/r/code-scanning/codeql/variant-analyses", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"language":"go","query_pack":"cGFjaw==","repositories":["o/a","o/b"]}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{
			"id": 1,
			"controller_repo": {"id": 10, "full_name": "o/r"},
			"actor": {"login": "u"},
			"query_language": "go",
			"query_pack_url": "https://example.com/pack",
			"created_at": `+referenceTimeStr+`,
			"updated_at": `+referenceTimeStr+`,
			"completed_at": null,
			"status": "in_progress"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.CodeScanning.CreateCodeQLVariantAnalysis(ctx, "o", "r", body)
	if err != nil {
		t.Errorf("CodeScanning.CreateCodeQLVariantAnalysis returned error: %v", err)
	}

	want := &CodeQLVariantAnalysis{
		ID:             1,
		ControllerRepo: &Repository{ID: new(int64(10)), FullName: new("o/r")},
		Actor:          &User{Login: new("u")},
		QueryLanguage:  "go",
		QueryPackURL:   "https://example.com/pack",
		CreatedAt:      &referenceTimestamp,
		UpdatedAt:      &referenceTimestamp,
		Status:         "in_progress",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("CodeScanning.CreateCodeQLVariantAnalysis mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateCodeQLVariantAnalysis"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.CodeScanning.CreateCodeQLVariantAnalysis(ctx, "\n", "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.CodeScanning.CreateCodeQLVariantAnalysis(ctx, "o", "r", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCodeScanningService_GetCodeQLVariantAnalysis(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/code-scanning/codeql/variant-analyses/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"id": 1,
			"controller_repo": {"id": 10},
			"actor": {"login": "u"},
			"query_language": "go",
			"query_pack_url": "https://example.com/pack",
			"created_at": `+referenceTimeStr+`,
			"updated_at": `+referenceTimeStr+`,
			"completed_at": `+referenceTimeStr+`,
			"status": "failed",
			"actions_workflow_run_id": 3,
			"failure_reason": "internal_error",
			"scanned_repositories": [
				{"repository": {"id": 11}, "analysis_status": "succeeded", "result_count": 0, "artifact_size_in_bytes": 5},
				{"repository": {"id": 12}, "analysis_status": "failed", "failure_message": "m"}
			],
			"skipped_repositories": {
				"access_mismatch_repos": {"repository_count": 1, "repositories": [{"id": 13}]},
				"not_found_repos": {"repository_count": 2, "repository_full_names": ["o/x", "o/y"]},
				"no_codeql_db_repos": {"repository_count": 1, "repositories": [{"id": 14}]},
				"over_limit_repos": {"repository_count": 0, "repositories": []}
			}
		}`)
	})

	ctx := t.Context()
	got, _, err := client.CodeScanning.GetCodeQLVariantAnalysis(ctx, "o", "r", 1)
	if err != nil {
		t.Errorf("CodeScanning.GetCodeQLVariantAnalysis returned error: %v", err)
	}

	want := &CodeQLVariantAnalysis{
		ID:                   1,
		ControllerRepo:       &Repository{ID: new(int64(10))},
		Actor:                &User{Login: new("u")},
		QueryLanguage:        "go",
		QueryPackURL:         "https://example.com/pack",
		CreatedAt:            &referenceTimestamp,
		UpdatedAt:            &referenceTimestamp,
		CompletedAt:          &referenceTimestamp,
		Status:               "failed",
		ActionsWorkflowRunID: new(int64(3)),
		FailureReason:        new("internal_error"),
		ScannedRepositories: []*CodeQLVariantAnalysisRepo{
			{Repository: &Repository{ID: new(int64(11))}, AnalysisStatus: "succeeded", ResultCount: new(0), ArtifactSizeInBytes: new(int64(5))},
			{Repository: &Repository{ID: new(int64(12))}, AnalysisStatus: "failed", FailureMessage: new("m")},
		},
		SkippedRepositories: &CodeQLVariantAnalysisSkippedRepos{
			AccessMismatchRepos: &CodeQLVariantAnalysisSkippedRepoGroup{RepositoryCount: 1, Repositories: []*Repository{{ID: new(int64(13))}}},
			NotFoundRepos:       &CodeQLVariantAnalysisNotFoundRepoGroup{RepositoryCount: 2, RepositoryFullNames: []string{"o/x", "o/y"}},
			NoCodeQLDBRepos:     &CodeQLVariantAnalysisSkippedRepoGroup{RepositoryCount: 1, Repositories: []*Repository{{ID: new(int64(14))}}},
			OverLimitRepos:      &CodeQLVariantAnalysisSkippedRepoGroup{RepositoryCount: 0, Repositories: []*Repository{}},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("CodeScanning.GetCodeQLVariantAnalysis mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetCodeQLVariantAnalysis"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.CodeScanning.GetCodeQLVariantAnalysis(ctx, "\n", "\n", 1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.CodeScanning.GetCodeQLVariantAnalysis(ctx, "o", "r", 1)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCodeScanningService_GetCodeQLVariantAnalysisRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/code-scanning/codeql/variant-analyses/1/repos/ro/rn", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"repository": {"id": 11},
			"analysis_status": "succeeded",
			"artifact_size_in_bytes": 5,
			"result_count": 2,
			"database_commit_sha": "abc",
			"source_location_prefix": "/src",
			"artifact_url": "https://example.com/artifact"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.CodeScanning.GetCodeQLVariantAnalysisRepo(ctx, "o", "r", 1, "ro", "rn")
	if err != nil {
		t.Errorf("CodeScanning.GetCodeQLVariantAnalysisRepo returned error: %v", err)
	}

	want := &CodeQLVariantAnalysisRepo{
		Repository:           &Repository{ID: new(int64(11))},
		AnalysisStatus:       "succeeded",
		ResultCount:          new(2),
		ArtifactSizeInBytes:  new(int64(5)),
		DatabaseCommitSHA:    new("abc"),
		SourceLocationPrefix: new("/src"),
		ArtifactURL:          new("https://example.com/artifact"),
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("CodeScanning.GetCodeQLVariantAnalysisRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetCodeQLVariantAnalysisRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.CodeScanning.GetCodeQLVariantAnalysisRepo(ctx, "\n", "\n", 1, "ro", "rn")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.CodeScanning.GetCodeQLVariantAnalysisRepo(ctx, "o", "r", 1, "ro", "rn")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
