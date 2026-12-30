// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestSecurityAdvisoriesService_ListRepositorySecurityAdvisoryComments(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{
			"since":    "2026-01-02T03:04:05Z",
			"page":     "2",
			"per_page": "30",
		})
		fmt.Fprint(w, `[{
			"id": 42,
			"node_id": "IC_kwDO123",
			"url": "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments/42",
			"html_url": "https://github.com/o/r/security/advisories/GHSA-1234-5678-90ab#comment-42",
			"body": "Reproduced on main.",
			"user": {"login": "octocat"},
			"created_at": "2026-01-02T03:04:05Z",
			"updated_at": "2026-01-02T03:05:00Z",
			"advisory_url": "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab",
			"author_association": "OWNER"
		}]`)
	})

	since := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	opts := &ListRepositorySecurityAdvisoryCommentsOptions{
		Since:       &since,
		ListOptions: ListOptions{Page: 2, PerPage: 30},
	}

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.ListRepositorySecurityAdvisoryComments(ctx, "o", "r", "GHSA-1234-5678-90ab", opts)
	if err != nil {
		t.Errorf("SecurityAdvisories.ListRepositorySecurityAdvisoryComments returned error: %v", err)
	}

	want := []*RepoAdvisoryComment{
		{
			ID:                42,
			NodeID:            "IC_kwDO123",
			URL:               "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments/42",
			HTMLURL:           "https://github.com/o/r/security/advisories/GHSA-1234-5678-90ab#comment-42",
			Body:              "Reproduced on main.",
			User:              &User{Login: new("octocat")},
			CreatedAt:         Timestamp{since},
			UpdatedAt:         Timestamp{time.Date(2026, time.January, 2, 3, 5, 0, 0, time.UTC)},
			AdvisoryURL:       "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab",
			AuthorAssociation: "OWNER",
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.ListRepositorySecurityAdvisoryComments mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListRepositorySecurityAdvisoryComments"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.ListRepositorySecurityAdvisoryComments(ctx, "\n", "\n", "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.ListRepositorySecurityAdvisoryComments(ctx, "o", "r", "GHSA-1234-5678-90ab", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecurityAdvisoriesService_CreateRepositorySecurityAdvisoryComment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RepoAdvisoryCommentRequest{Body: "Investigating this report."}

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"body": "Investigating this report."}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id": 42, "body": "Investigating this report."}`)
	})

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.CreateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-1234-5678-90ab", input)
	if err != nil {
		t.Errorf("SecurityAdvisories.CreateRepositorySecurityAdvisoryComment returned error: %v", err)
	}

	want := &RepoAdvisoryComment{
		ID:   42,
		Body: "Investigating this report.",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.CreateRepositorySecurityAdvisoryComment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateRepositorySecurityAdvisoryComment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.CreateRepositorySecurityAdvisoryComment(ctx, "\n", "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.CreateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-1234-5678-90ab", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecurityAdvisoriesService_GetRepositorySecurityAdvisoryComment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"id": 42, "body": "Confirmed fix in v1.2.3."}`)
	})

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.GetRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-1234-5678-90ab", 42)
	if err != nil {
		t.Errorf("SecurityAdvisories.GetRepositorySecurityAdvisoryComment returned error: %v", err)
	}

	want := &RepoAdvisoryComment{
		ID:   42,
		Body: "Confirmed fix in v1.2.3.",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.GetRepositorySecurityAdvisoryComment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetRepositorySecurityAdvisoryComment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.GetRepositorySecurityAdvisoryComment(ctx, "\n", "\n", "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.GetRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-1234-5678-90ab", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecurityAdvisoriesService_UpdateRepositorySecurityAdvisoryComment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RepoAdvisoryCommentRequest{Body: "Updated impact summary."}

	mux.HandleFunc("/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"body": "Updated impact summary."}`)
		fmt.Fprint(w, `{"id": 42, "body": "Updated impact summary."}`)
	})

	ctx := t.Context()
	got, _, err := client.SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-1234-5678-90ab", 42, input)
	if err != nil {
		t.Errorf("SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment returned error: %v", err)
	}

	want := &RepoAdvisoryComment{
		ID:   42,
		Body: "Updated impact summary.",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateRepositorySecurityAdvisoryComment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment(ctx, "\n", "\n", "\n", 42, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecurityAdvisories.UpdateRepositorySecurityAdvisoryComment(ctx, "o", "r", "GHSA-1234-5678-90ab", 42, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestRepoAdvisoryComment_Marshal(t *testing.T) {
	t.Parallel()
	testJSONMarshal(t, &RepoAdvisoryComment{}, `{
		"id": 0,
		"node_id": "",
		"url": "",
		"html_url": "",
		"body": "",
		"created_at": "0001-01-01T00:00:00Z",
		"updated_at": "0001-01-01T00:00:00Z",
		"advisory_url": "",
		"author_association": ""
	}`)

	u := &RepoAdvisoryComment{
		ID:                42,
		NodeID:            "IC_kwDO123",
		URL:               "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments/42",
		HTMLURL:           "https://github.com/o/r/security/advisories/GHSA-1234-5678-90ab#comment-42",
		Body:              "Reproduced on main.",
		User:              &User{Login: new("octocat")},
		CreatedAt:         Timestamp{referenceTime},
		UpdatedAt:         Timestamp{referenceTime},
		AdvisoryURL:       "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab",
		AuthorAssociation: "OWNER",
	}

	want := `{
		"id": 42,
		"node_id": "IC_kwDO123",
		"url": "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab/comments/42",
		"html_url": "https://github.com/o/r/security/advisories/GHSA-1234-5678-90ab#comment-42",
		"body": "Reproduced on main.",
		"user": {
			"login": "octocat"
		},
		"created_at": ` + referenceTimeStr + `,
		"updated_at": ` + referenceTimeStr + `,
		"advisory_url": "https://api.github.com/repos/o/r/security-advisories/GHSA-1234-5678-90ab",
		"author_association": "OWNER"
	}`

	testJSONMarshal(t, u, want)
}
