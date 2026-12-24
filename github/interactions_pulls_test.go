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

func TestInteractionsService_GetPullRequestCreationCapForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/interaction-limits/pulls/creation-cap", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"enabled":true,"max_open_pull_requests":5,"include_drafts":true}`)
	})

	ctx := t.Context()
	creationCap, _, err := client.Interactions.GetPullRequestCreationCapForRepo(ctx, "o", "r")
	if err != nil {
		t.Errorf("Interactions.GetPullRequestCreationCapForRepo returned error: %v", err)
	}

	want := &PullRequestCreationCap{Enabled: true, MaxOpenPullRequests: 5, IncludeDrafts: true}
	if diff := cmp.Diff(want, creationCap); diff != "" {
		t.Errorf("Interactions.GetPullRequestCreationCapForRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetPullRequestCreationCapForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Interactions.GetPullRequestCreationCapForRepo(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Interactions.GetPullRequestCreationCapForRepo(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestInteractionsService_UpdatePullRequestCreationCapForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdatePullRequestCreationCapRequest{Enabled: false, MaxOpenPullRequests: new(5), IncludeDrafts: new(false)}

	mux.HandleFunc("/repos/o/r/interaction-limits/pulls/creation-cap", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"enabled":false,"max_open_pull_requests":5,"include_drafts":false}`)
		fmt.Fprint(w, `{"enabled":true,"max_open_pull_requests":5,"include_drafts":true}`)
	})

	ctx := t.Context()
	creationCap, _, err := client.Interactions.UpdatePullRequestCreationCapForRepo(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Interactions.UpdatePullRequestCreationCapForRepo returned error: %v", err)
	}

	want := &PullRequestCreationCap{Enabled: true, MaxOpenPullRequests: 5, IncludeDrafts: true}
	if diff := cmp.Diff(want, creationCap); diff != "" {
		t.Errorf("Interactions.UpdatePullRequestCreationCapForRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdatePullRequestCreationCapForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Interactions.UpdatePullRequestCreationCapForRepo(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Interactions.UpdatePullRequestCreationCapForRepo(ctx, "o", "r", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestInteractionsService_GetPullRequestCreationCapForOrg(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/interaction-limits/pulls/creation-cap", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"enabled":true,"max_open_pull_requests":5,"include_drafts":true}`)
	})

	ctx := t.Context()
	creationCap, _, err := client.Interactions.GetPullRequestCreationCapForOrg(ctx, "o")
	if err != nil {
		t.Errorf("Interactions.GetPullRequestCreationCapForOrg returned error: %v", err)
	}

	want := &PullRequestCreationCap{Enabled: true, MaxOpenPullRequests: 5, IncludeDrafts: true}
	if diff := cmp.Diff(want, creationCap); diff != "" {
		t.Errorf("Interactions.GetPullRequestCreationCapForOrg mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetPullRequestCreationCapForOrg"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Interactions.GetPullRequestCreationCapForOrg(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Interactions.GetPullRequestCreationCapForOrg(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestInteractionsService_UpdatePullRequestCreationCapForOrg(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdatePullRequestCreationCapRequest{Enabled: false, MaxOpenPullRequests: new(5), IncludeDrafts: new(false)}

	mux.HandleFunc("/orgs/o/interaction-limits/pulls/creation-cap", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"enabled":false,"max_open_pull_requests":5,"include_drafts":false}`)
		fmt.Fprint(w, `{"enabled":true,"max_open_pull_requests":5,"include_drafts":true}`)
	})

	ctx := t.Context()
	creationCap, _, err := client.Interactions.UpdatePullRequestCreationCapForOrg(ctx, "o", input)
	if err != nil {
		t.Errorf("Interactions.UpdatePullRequestCreationCapForOrg returned error: %v", err)
	}

	want := &PullRequestCreationCap{Enabled: true, MaxOpenPullRequests: 5, IncludeDrafts: true}
	if diff := cmp.Diff(want, creationCap); diff != "" {
		t.Errorf("Interactions.UpdatePullRequestCreationCapForOrg mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdatePullRequestCreationCapForOrg"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Interactions.UpdatePullRequestCreationCapForOrg(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Interactions.UpdatePullRequestCreationCapForOrg(ctx, "o", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestInteractionsService_ListPullRequestCreationCapBypassUsersForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/interaction-limits/pulls/bypass-list", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"login":"octocat","id":1}]`)
	})

	ctx := t.Context()
	users, _, err := client.Interactions.ListPullRequestCreationCapBypassUsersForRepo(ctx, "o", "r")
	if err != nil {
		t.Errorf("Interactions.ListPullRequestCreationCapBypassUsersForRepo returned error: %v", err)
	}

	want := []*User{{Login: new("octocat"), ID: new(int64(1))}}
	if diff := cmp.Diff(want, users); diff != "" {
		t.Errorf("Interactions.ListPullRequestCreationCapBypassUsersForRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListPullRequestCreationCapBypassUsersForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Interactions.ListPullRequestCreationCapBypassUsersForRepo(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Interactions.ListPullRequestCreationCapBypassUsersForRepo(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestInteractionsService_AddPullRequestCreationCapBypassUsersForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := PullRequestCreationCapBypassUsersRequest{Users: []string{"octocat", "monalisa"}}

	mux.HandleFunc("/repos/o/r/interaction-limits/pulls/bypass-list", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"users":["octocat","monalisa"]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Interactions.AddPullRequestCreationCapBypassUsersForRepo(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Interactions.AddPullRequestCreationCapBypassUsersForRepo returned error: %v", err)
	}

	const methodName = "AddPullRequestCreationCapBypassUsersForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Interactions.AddPullRequestCreationCapBypassUsersForRepo(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Interactions.AddPullRequestCreationCapBypassUsersForRepo(ctx, "o", "r", input)
	})
}

func TestInteractionsService_RemovePullRequestCreationCapBypassUsersFromRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := PullRequestCreationCapBypassUsersRequest{Users: []string{"octocat", "monalisa"}}

	mux.HandleFunc("/repos/o/r/interaction-limits/pulls/bypass-list", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		testJSONBodyRaw(t, r, `{"users":["octocat","monalisa"]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Interactions.RemovePullRequestCreationCapBypassUsersFromRepo(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Interactions.RemovePullRequestCreationCapBypassUsersFromRepo returned error: %v", err)
	}

	const methodName = "RemovePullRequestCreationCapBypassUsersFromRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Interactions.RemovePullRequestCreationCapBypassUsersFromRepo(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Interactions.RemovePullRequestCreationCapBypassUsersFromRepo(ctx, "o", "r", input)
	})
}
