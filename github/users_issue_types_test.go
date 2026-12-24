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

func TestUsersService_ListIssueTypes(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/user/issue-types", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id":410,"node_id":"n","name":"Epic","description":"d","color":"green","is_enabled":true,"created_at":"2024-12-11T14:39:09Z","updated_at":"2024-12-11T14:39:09Z"}]`)
	})

	ctx := t.Context()
	issueTypes, _, err := client.Users.ListIssueTypes(ctx)
	if err != nil {
		t.Errorf("Users.ListIssueTypes returned error: %v", err)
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
		t.Errorf("Users.ListIssueTypes mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListIssueTypes"
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Users.ListIssueTypes(ctx)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestUsersService_CreateIssueType(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreateIssueTypeRequest{Name: "Epic", IsEnabled: false, Color: new("green")}

	mux.HandleFunc("/user/issue-types", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"name":"Epic","is_enabled":false,"color":"green"}`)
		fmt.Fprint(w, `{"id":410,"node_id":"n","name":"Epic","description":"d","color":"green","is_enabled":true,"created_at":"2024-12-11T14:39:09Z","updated_at":"2024-12-11T14:39:09Z"}`)
	})

	ctx := t.Context()
	issueType, _, err := client.Users.CreateIssueType(ctx, input)
	if err != nil {
		t.Errorf("Users.CreateIssueType returned error: %v", err)
	}

	want := &IssueType{
		ID:          new(int64(410)),
		NodeID:      new("n"),
		Name:        new("Epic"),
		Description: new("d"),
		Color:       new("green"),
		IsEnabled:   new(true),
		CreatedAt:   &Timestamp{time.Date(2024, time.December, 11, 14, 39, 9, 0, time.UTC)},
		UpdatedAt:   &Timestamp{time.Date(2024, time.December, 11, 14, 39, 9, 0, time.UTC)},
	}
	if diff := cmp.Diff(want, issueType); diff != "" {
		t.Errorf("Users.CreateIssueType mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateIssueType"
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Users.CreateIssueType(ctx, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestUsersService_UpdateIssueType(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateIssueTypeRequest{Name: "Epic", IsEnabled: false, Color: new("green")}

	mux.HandleFunc("/user/issue-types/410", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"name":"Epic","is_enabled":false,"color":"green"}`)
		fmt.Fprint(w, `{"id":410,"node_id":"n","name":"Epic","description":"d","color":"green","is_enabled":true,"created_at":"2024-12-11T14:39:09Z","updated_at":"2024-12-11T14:39:09Z"}`)
	})

	ctx := t.Context()
	issueType, _, err := client.Users.UpdateIssueType(ctx, 410, input)
	if err != nil {
		t.Errorf("Users.UpdateIssueType returned error: %v", err)
	}

	want := &IssueType{
		ID:          new(int64(410)),
		NodeID:      new("n"),
		Name:        new("Epic"),
		Description: new("d"),
		Color:       new("green"),
		IsEnabled:   new(true),
		CreatedAt:   &Timestamp{time.Date(2024, time.December, 11, 14, 39, 9, 0, time.UTC)},
		UpdatedAt:   &Timestamp{time.Date(2024, time.December, 11, 14, 39, 9, 0, time.UTC)},
	}
	if diff := cmp.Diff(want, issueType); diff != "" {
		t.Errorf("Users.UpdateIssueType mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateIssueType"
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Users.UpdateIssueType(ctx, 410, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestUsersService_DeleteIssueType(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/user/issue-types/410", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Users.DeleteIssueType(ctx, 410)
	if err != nil {
		t.Errorf("Users.DeleteIssueType returned error: %v", err)
	}

	const methodName = "DeleteIssueType"
	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Users.DeleteIssueType(ctx, 410)
	})
}
