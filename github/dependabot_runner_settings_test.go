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

func TestDependabotService_GetRepoRunnerSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"runner_type": "labeled",
			"runner_labels": ["dependabot"],
			"runner_group": "private-runners"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.GetRepoRunnerSettings(ctx, "o", "r")
	if err != nil {
		t.Errorf("Dependabot.GetRepoRunnerSettings returned error: %v", err)
	}

	want := &DependabotRunnerSettings{
		RunnerType:   "labeled",
		RunnerLabels: []string{"dependabot"},
		RunnerGroup:  new("private-runners"),
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.GetRepoRunnerSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetRepoRunnerSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.GetRepoRunnerSettings(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.GetRepoRunnerSettings(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_GetRepoRunnerSettings_standard(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"runner_type": "standard", "runner_labels": [], "runner_group": null}`)
	})

	got, _, err := client.Dependabot.GetRepoRunnerSettings(t.Context(), "o", "r")
	if err != nil {
		t.Errorf("Dependabot.GetRepoRunnerSettings returned error: %v", err)
	}

	want := &DependabotRunnerSettings{
		RunnerType:   "standard",
		RunnerLabels: []string{},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.GetRepoRunnerSettings mismatch (-want +got):\n%v", diff)
	}
}

func TestDependabotService_UpdateRepoRunnerSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateDependabotRunnerSettingsRequest{
		RunnerType:   "labeled",
		RunnerLabels: []string{"dependabot"},
		RunnerGroup:  new("private-runners"),
	}

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"runner_type": "labeled", "runner_labels": ["dependabot"], "runner_group": "private-runners"}`)
		fmt.Fprint(w, `{
			"runner_type": "labeled",
			"runner_labels": ["dependabot"],
			"runner_group": "private-runners"
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.UpdateRepoRunnerSettings(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Dependabot.UpdateRepoRunnerSettings returned error: %v", err)
	}

	want := &DependabotRunnerSettings{
		RunnerType:   "labeled",
		RunnerLabels: []string{"dependabot"},
		RunnerGroup:  new("private-runners"),
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.UpdateRepoRunnerSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateRepoRunnerSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.UpdateRepoRunnerSettings(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.UpdateRepoRunnerSettings(ctx, "o", "r", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_UpdateRepoRunnerSettings_standard(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	// "standard" accepts only runner_type, so the labels and group must be left out.
	input := UpdateDependabotRunnerSettingsRequest{RunnerType: "standard"}

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"runner_type": "standard"}`)
		fmt.Fprint(w, `{"runner_type": "standard", "runner_labels": [], "runner_group": null}`)
	})

	got, _, err := client.Dependabot.UpdateRepoRunnerSettings(t.Context(), "o", "r", input)
	if err != nil {
		t.Errorf("Dependabot.UpdateRepoRunnerSettings returned error: %v", err)
	}

	want := &DependabotRunnerSettings{
		RunnerType:   "standard",
		RunnerLabels: []string{},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.UpdateRepoRunnerSettings mismatch (-want +got):\n%v", diff)
	}
}
