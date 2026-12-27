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

func TestRepositoriesService_ListPlanningStatuses(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/planning-statuses", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id":2,"name":"Backlog","category":"backlog"},{"id":4,"name":"In progress","category":"started"}]`)
	})

	ctx := t.Context()
	statuses, _, err := client.Repositories.ListPlanningStatuses(ctx, "o", "r")
	if err != nil {
		t.Errorf("Repositories.ListPlanningStatuses returned error: %v", err)
	}

	want := []*PlanningStatus{
		{ID: new(int64(2)), Name: new("Backlog"), Category: new("backlog")},
		{ID: new(int64(4)), Name: new("In progress"), Category: new("started")},
	}
	if diff := cmp.Diff(want, statuses); diff != "" {
		t.Errorf("Repositories.ListPlanningStatuses mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListPlanningStatuses"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.ListPlanningStatuses(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.ListPlanningStatuses(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
