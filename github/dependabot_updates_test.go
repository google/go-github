// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestDependabotService_TriggerVersionUpdate(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := TriggerDependabotVersionUpdateRequest{
		PackageEcosystem: "npm",
		Directory:        "/",
		TargetBranch:     new("main"),
	}

	mux.HandleFunc("/repos/o/r/dependabot/updates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"package_ecosystem": "npm", "directory": "/", "target_branch": "main"}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{
			"job_id": 9001,
			"update_config_id": 42,
			"status": "queued",
			"finished_at": null,
			"trigger": "api",
			"package_ecosystem": "npm",
			"directories": ["/"],
			"target_branch": "main",
			"multi_ecosystem_group": null,
			"pull_requests": [],
			"errors": [],
			"html_url": "https://github.com/o/r/network/updates/9001"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.TriggerVersionUpdate(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Dependabot.TriggerVersionUpdate returned error: %v", err)
	}

	want := &DependabotUpdateJob{
		JobID:            9001,
		UpdateConfigID:   42,
		Status:           "queued",
		Trigger:          "api",
		PackageEcosystem: new("npm"),
		Directories:      []string{"/"},
		TargetBranch:     "main",
		PullRequests:     []int{},
		Errors:           []*DependabotUpdateJobError{},
		HTMLURL:          "https://github.com/o/r/network/updates/9001",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerVersionUpdate mismatch (-want +got):\n%v", diff)
	}

	const methodName = "TriggerVersionUpdate"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.TriggerVersionUpdate(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.TriggerVersionUpdate(ctx, "o", "r", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_TriggerVersionUpdate_Accepted(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := TriggerDependabotVersionUpdateRequest{
		PackageEcosystem: "npm",
		Directory:        "/",
	}

	mux.HandleFunc("/repos/o/r/dependabot/updates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"job_id": 9002, "status": "queued"}`)
	})

	ctx := t.Context()
	got, resp, err := client.Dependabot.TriggerVersionUpdate(ctx, "o", "r", input)
	if err != nil {
		t.Fatalf("Dependabot.TriggerVersionUpdate returned error: %v", err)
	}
	if resp.StatusCode != http.StatusAccepted {
		t.Errorf("Dependabot.TriggerVersionUpdate status = %v, want %v", resp.StatusCode, http.StatusAccepted)
	}

	want := &DependabotUpdateJob{
		JobID:  9002,
		Status: "queued",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerVersionUpdate mismatch (-want +got):\n%v", diff)
	}
}

func TestDependabotService_TriggerVersionUpdate_AcceptedInvalidJSON(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := TriggerDependabotVersionUpdateRequest{
		PackageEcosystem: "npm",
		Directory:        "/",
	}

	mux.HandleFunc("/repos/o/r/dependabot/updates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{invalid`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.TriggerVersionUpdate(ctx, "o", "r", input)
	if got != nil {
		t.Errorf("Dependabot.TriggerVersionUpdate = %#v, want nil", got)
	}
	if err == nil {
		t.Fatal("Dependabot.TriggerVersionUpdate expected error on invalid 202 JSON, got nil")
	}
	if _, ok := errors.AsType[*AcceptedError](err); ok {
		t.Fatal("Dependabot.TriggerVersionUpdate expected JSON unmarshal error, got *AcceptedError")
	}
}

func TestDependabotService_TriggerMultiEcosystemGroupUpdate(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates/multi-ecosystem-groups/frontend", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{
			"multi_ecosystem_group": "frontend",
			"jobs": [{
				"job_id": 9001,
				"update_config_id": 42,
				"status": "queued",
				"trigger": "api",
				"package_ecosystem": "npm",
				"directories": ["/"],
				"target_branch": "main",
				"multi_ecosystem_group": "frontend",
				"pull_requests": [],
				"errors": [],
				"html_url": "https://github.com/o/r/network/updates/9001"
			}]
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "o", "r", "frontend")
	if err != nil {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate returned error: %v", err)
	}

	want := &DependabotMultiEcosystemGroupUpdate{
		MultiEcosystemGroup: "frontend",
		Jobs: []*DependabotUpdateJob{
			{
				JobID:               9001,
				UpdateConfigID:      42,
				Status:              "queued",
				Trigger:             "api",
				PackageEcosystem:    new("npm"),
				Directories:         []string{"/"},
				TargetBranch:        "main",
				MultiEcosystemGroup: new("frontend"),
				PullRequests:        []int{},
				Errors:              []*DependabotUpdateJobError{},
				HTMLURL:             "https://github.com/o/r/network/updates/9001",
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate mismatch (-want +got):\n%v", diff)
	}

	const methodName = "TriggerMultiEcosystemGroupUpdate"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "\n", "\n", "frontend")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "o", "r", "frontend")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_TriggerMultiEcosystemGroupUpdate_Accepted(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates/multi-ecosystem-groups/", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		const wantPath = "/repos/o/r/dependabot/updates/multi-ecosystem-groups/front%20end"
		if gotPath := r.URL.EscapedPath(); gotPath != wantPath {
			t.Errorf("Request escaped path = %q, want %q", gotPath, wantPath)
		}
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"multi_ecosystem_group": "front end", "jobs": [{"job_id": 9003, "status": "queued"}]}`)
	})

	ctx := t.Context()
	got, resp, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "o", "r", "front end")
	if err != nil {
		t.Fatalf("Dependabot.TriggerMultiEcosystemGroupUpdate returned error: %v", err)
	}
	if resp.StatusCode != http.StatusAccepted {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate status = %v, want %v", resp.StatusCode, http.StatusAccepted)
	}

	want := &DependabotMultiEcosystemGroupUpdate{
		MultiEcosystemGroup: "front end",
		Jobs: []*DependabotUpdateJob{
			{JobID: 9003, Status: "queued"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate mismatch (-want +got):\n%v", diff)
	}
}

func TestDependabotService_TriggerMultiEcosystemGroupUpdate_AcceptedInvalidJSON(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates/multi-ecosystem-groups/frontend", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{invalid`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "o", "r", "frontend")
	if got != nil {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate = %#v, want nil", got)
	}
	if err == nil {
		t.Fatal("Dependabot.TriggerMultiEcosystemGroupUpdate expected error on invalid 202 JSON, got nil")
	}
	if _, ok := errors.AsType[*AcceptedError](err); ok {
		t.Fatal("Dependabot.TriggerMultiEcosystemGroupUpdate expected JSON unmarshal error, got *AcceptedError")
	}
}

func TestDependabotService_GetUpdateJob(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	finished := time.Date(2026, time.October, 30, 16, 2, 11, 0, time.UTC)

	mux.HandleFunc("/repos/o/r/dependabot/updates/9001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"job_id": 9001,
			"update_config_id": 42,
			"status": "completed_with_errors",
			"finished_at": "2026-10-30T16:02:11Z",
			"trigger": "api",
			"package_ecosystem": "npm",
			"directories": ["/"],
			"target_branch": "main",
			"multi_ecosystem_group": null,
			"pull_requests": [412],
			"errors": [{"type": "dependency_file_not_found", "message": "No package.json in /"}],
			"html_url": "https://github.com/o/r/network/updates/9001"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.GetUpdateJob(ctx, "o", "r", 9001)
	if err != nil {
		t.Errorf("Dependabot.GetUpdateJob returned error: %v", err)
	}

	want := &DependabotUpdateJob{
		JobID:            9001,
		UpdateConfigID:   42,
		Status:           "completed_with_errors",
		FinishedAt:       &Timestamp{finished},
		Trigger:          "api",
		PackageEcosystem: new("npm"),
		Directories:      []string{"/"},
		TargetBranch:     "main",
		PullRequests:     []int{412},
		Errors: []*DependabotUpdateJobError{
			{Type: "dependency_file_not_found", Message: "No package.json in /"},
		},
		HTMLURL: "https://github.com/o/r/network/updates/9001",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.GetUpdateJob mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetUpdateJob"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.GetUpdateJob(ctx, "\n", "\n", 9001)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.GetUpdateJob(ctx, "o", "r", 9001)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotUpdateJob_Marshal(t *testing.T) {
	t.Parallel()
	testJSONMarshal(t, &DependabotUpdateJob{}, `{
		"job_id": 0,
		"update_config_id": 0,
		"status": "",
		"trigger": "",
		"target_branch": "",
		"html_url": ""
	}`)

	u := &DependabotUpdateJob{
		JobID:               9001,
		UpdateConfigID:      42,
		Status:              "completed",
		FinishedAt:          &Timestamp{referenceTime},
		Trigger:             "api",
		PackageEcosystem:    new("npm"),
		Directories:         []string{"/"},
		TargetBranch:        "main",
		MultiEcosystemGroup: new("frontend"),
		PullRequests:        []int{412},
		Errors: []*DependabotUpdateJobError{
			{Type: "dependency_file_not_found", Message: "No package.json in /"},
		},
		HTMLURL: "https://github.com/o/r/network/updates/9001",
	}

	want := `{
		"job_id": 9001,
		"update_config_id": 42,
		"status": "completed",
		"finished_at": ` + referenceTimeStr + `,
		"trigger": "api",
		"package_ecosystem": "npm",
		"directories": ["/"],
		"target_branch": "main",
		"multi_ecosystem_group": "frontend",
		"pull_requests": [412],
		"errors": [{"type": "dependency_file_not_found", "message": "No package.json in /"}],
		"html_url": "https://github.com/o/r/network/updates/9001"
	}`

	testJSONMarshal(t, u, want)
}

func TestDependabotMultiEcosystemGroupUpdate_Marshal(t *testing.T) {
	t.Parallel()
	testJSONMarshal(t, &DependabotMultiEcosystemGroupUpdate{}, `{"multi_ecosystem_group": ""}`)

	u := &DependabotMultiEcosystemGroupUpdate{
		MultiEcosystemGroup: "frontend",
		Jobs: []*DependabotUpdateJob{
			{JobID: 9001, Status: "queued"},
		},
	}

	want := `{
		"multi_ecosystem_group": "frontend",
		"jobs": [{
			"job_id": 9001,
			"update_config_id": 0,
			"status": "queued",
			"trigger": "",
			"target_branch": "",
			"html_url": ""
		}]
	}`

	testJSONMarshal(t, u, want)
}
