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

func TestRepositoriesService_ListIssueTypes(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issue-types", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id":410,"node_id":"n","name":"Epic","description":"d","color":"green","is_enabled":true,"created_at":"2024-12-11T14:39:09Z","updated_at":"2024-12-11T14:39:09Z"}]`)
	})

	ctx := t.Context()
	issueTypes, _, err := client.Repositories.ListIssueTypes(ctx, "o", "r")
	if err != nil {
		t.Errorf("Repositories.ListIssueTypes returned error: %v", err)
	}

	want := []*IssueType{{
		ID:          new(int64(410)),
		NodeID:      new("n"),
		Name:        new("Epic"),
		Description: new("d"),
		Color:       new("green"),
		IsEnabled:   new(true),
		CreatedAt:   &Timestamp{time.Date(2024, time.December, 11, 14, 39, 9, 0, time.UTC)},
		UpdatedAt:   &Timestamp{time.Date(2024, time.December, 11, 14, 39, 9, 0, time.UTC)},
	}}
	if diff := cmp.Diff(want, issueTypes); diff != "" {
		t.Errorf("Repositories.ListIssueTypes mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListIssueTypes"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.ListIssueTypes(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.ListIssueTypes(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
