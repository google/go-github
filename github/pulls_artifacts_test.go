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

func TestPullRequestArtifact_String(t *testing.T) {
	t.Parallel()
	v := PullRequestArtifact{
		ID:             0,
		Number:         0,
		Type:           "",
		Name:           "",
		Body:           "",
		CommitOID:      new(""),
		Creator:        PullRequestArtifactActor{},
		UpdatedByActor: &PullRequestArtifactActor{},
		CreatedAt:      &Timestamp{},
		UpdatedAt:      &Timestamp{},
	}
	want := `github.PullRequestArtifact{ID:0, Number:0, Type:"", Name:"", Body:"", CommitOID:"", Creator:github.PullRequestArtifactActor{Login:"", ID:0}, UpdatedByActor:github.PullRequestArtifactActor{Login:"", ID:0}, CreatedAt:github.Timestamp{0001-01-01 00:00:00 +0000 UTC}, UpdatedAt:github.Timestamp{0001-01-01 00:00:00 +0000 UTC}}`
	if got := v.String(); got != want {
		t.Errorf("PullRequestArtifact.String = %v, want %v", got, want)
	}
}

func TestPullRequestArtifactWithVersions_String(t *testing.T) {
	t.Parallel()
	v := PullRequestArtifactWithVersions{Artifact: PullRequestArtifact{}}
	want := `github.PullRequestArtifactWithVersions{Artifact:github.PullRequestArtifact{ID:0, Number:0, Type:"", Name:"", Body:"", Creator:github.PullRequestArtifactActor{Login:"", ID:0}}, HasNextPage:false}`
	if got := v.String(); got != want {
		t.Errorf("PullRequestArtifactWithVersions.String = %v, want %v", got, want)
	}
}

func TestPullRequestArtifactVersion_String(t *testing.T) {
	t.Parallel()
	v := PullRequestArtifactVersion{CommitOID: new(""), Actor: &PullRequestArtifactActor{Login: "octocat", ID: 1}, CreatedAt: &Timestamp{}}
	want := `github.PullRequestArtifactVersion{Version:0, Name:"", Body:"", CommitOID:"", Actor:github.PullRequestArtifactActor{Login:"octocat", ID:1}, CreatedAt:github.Timestamp{0001-01-01 00:00:00 +0000 UTC}}`
	if got := v.String(); got != want {
		t.Errorf("PullRequestArtifactVersion.String = %v, want %v", got, want)
	}
}

func TestPullRequestsService_ListArtifacts(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)
	mux.HandleFunc("/repos/o/r/pulls/42/artifacts", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "50", "commit_oid": "all"})
		fmt.Fprint(w, `[{"id":9001,"number":3,"type":"generic","name":"test-results","body":"passed","commit_oid":null}]`)
	})

	opts := &PullRequestArtifactListOptions{CommitOID: "all", ListOptions: ListOptions{Page: 2, PerPage: 50}}
	got, _, err := client.PullRequests.ListArtifacts(t.Context(), "o", "r", 42, opts)
	if err != nil {
		t.Fatalf("PullRequests.ListArtifacts returned error: %v", err)
	}
	want := []*PullRequestArtifact{{ID: 9001, Number: 3, Type: "generic", Name: "test-results", Body: "passed"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PullRequests.ListArtifacts mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListArtifacts"
	testBadOptions(t, methodName, func() error {
		_, _, err := client.PullRequests.ListArtifacts(t.Context(), "\n", "\n", 42, opts)
		return err
	})
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.PullRequests.ListArtifacts(t.Context(), "o", "r", 42, opts)
		if got != nil {
			t.Errorf("%v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestPullRequestsService_GetArtifact(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)
	mux.HandleFunc("/repos/o/r/pulls/42/artifacts/3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "10"})
		fmt.Fprint(w, `{"artifact":{"id":9001,"number":3,"type":"embedded_html","name":"report","body":"<h1>ok</h1>","commit_oid":"abc","creator":{"id":12,"login":"author"}},"versions":[{"version":2,"name":"report","body":"<h1>ok</h1>","commit_oid":"abc","actor":{"id":13,"login":"editor"}}],"has_next_page":true}`)
	})

	got, _, err := client.PullRequests.GetArtifact(t.Context(), "o", "r", 42, 3, &ListOptions{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatalf("PullRequests.GetArtifact returned error: %v", err)
	}
	want := &PullRequestArtifactWithVersions{
		Artifact:    PullRequestArtifact{ID: 9001, Number: 3, Type: "embedded_html", Name: "report", Body: "<h1>ok</h1>", CommitOID: new("abc"), Creator: PullRequestArtifactActor{ID: 12, Login: "author"}},
		Versions:    []*PullRequestArtifactVersion{{Version: 2, Name: "report", Body: "<h1>ok</h1>", CommitOID: new("abc"), Actor: &PullRequestArtifactActor{ID: 13, Login: "editor"}}},
		HasNextPage: true,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PullRequests.GetArtifact mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetArtifact"
	testBadOptions(t, methodName, func() error {
		_, _, err := client.PullRequests.GetArtifact(t.Context(), "\n", "\n", 42, 3, &ListOptions{Page: 1})
		return err
	})
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.PullRequests.GetArtifact(t.Context(), "o", "r", 42, 3, nil)
		if got != nil {
			t.Errorf("GetArtifact = %#v, want nil", got)
		}
		return resp, err
	})
}

func TestPullRequestsService_CreateOrUpdateArtifact(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)
	input := CreatePullRequestArtifactRequest{Type: new("embedded_html"), Body: "<h1>ok</h1>", CommitOID: new("abc")}
	mux.HandleFunc("/repos/o/r/pulls/42/artifacts/report", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBody(t, r, input)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":9001,"number":3,"type":"embedded_html","name":"report","body":"<h1>ok</h1>","commit_oid":"abc"}`)
	})
	got, _, err := client.PullRequests.CreateOrUpdateArtifact(t.Context(), "o", "r", 42, "report", input)
	if err != nil {
		t.Fatalf("PullRequests.CreateOrUpdateArtifact returned error: %v", err)
	}
	want := &PullRequestArtifact{ID: 9001, Number: 3, Type: "embedded_html", Name: "report", Body: "<h1>ok</h1>", CommitOID: new("abc")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PullRequests.CreateOrUpdateArtifact mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateOrUpdateArtifact"
	testBadOptions(t, methodName, func() error {
		_, _, err := client.PullRequests.CreateOrUpdateArtifact(t.Context(), "\n", "\n", 42, "report", input)
		return err
	})
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.PullRequests.CreateOrUpdateArtifact(t.Context(), "o", "r", 42, "report", input)
		if got != nil {
			t.Errorf("CreateOrUpdateArtifact = %#v, want nil", got)
		}
		return resp, err
	})
}

func TestPullRequestsService_UpdateArtifact(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)
	input := UpdatePullRequestArtifactRequest{Body: new("updated"), CommitOID: new("def")}
	mux.HandleFunc("/repos/o/r/pulls/42/artifacts/3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `{"id":9001,"number":3,"type":"generic","name":"report","body":"updated","commit_oid":"def"}`)
	})
	got, _, err := client.PullRequests.UpdateArtifact(t.Context(), "o", "r", 42, "3", input)
	if err != nil {
		t.Fatalf("PullRequests.UpdateArtifact returned error: %v", err)
	}
	want := &PullRequestArtifact{ID: 9001, Number: 3, Type: "generic", Name: "report", Body: "updated", CommitOID: new("def")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PullRequests.UpdateArtifact mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateArtifact"
	testBadOptions(t, methodName, func() error {
		_, _, err := client.PullRequests.UpdateArtifact(t.Context(), "\n", "\n", 42, "3", input)
		return err
	})
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.PullRequests.UpdateArtifact(t.Context(), "o", "r", 42, "3", input)
		if got != nil {
			t.Errorf("UpdateArtifact = %#v, want nil", got)
		}
		return resp, err
	})
}

func TestPullRequestsService_DeleteArtifact(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)
	mux.HandleFunc("/repos/o/r/pulls/42/artifacts/report", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})
	_, err := client.PullRequests.DeleteArtifact(t.Context(), "o", "r", 42, "report")
	if err != nil {
		t.Fatalf("PullRequests.DeleteArtifact returned error: %v", err)
	}

	const methodName = "DeleteArtifact"
	testBadOptions(t, methodName, func() error {
		_, err := client.PullRequests.DeleteArtifact(t.Context(), "\n", "\n", 42, "report")
		return err
	})
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.PullRequests.DeleteArtifact(t.Context(), "o", "r", 42, "report")
	})
}
