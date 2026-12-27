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

func TestIssuesService_ListRelatedIssues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/relates_to", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2"})
		fmt.Fprint(w, `[{"id":42,"number":7,"title":"t"}]`)
	})

	ctx := t.Context()
	opts := &ListOptions{Page: 2}
	issues, _, err := client.Issues.ListRelatedIssues(ctx, "o", "r", 1, opts)
	if err != nil {
		t.Errorf("Issues.ListRelatedIssues returned error: %v", err)
	}

	want := []*Issue{{ID: new(int64(42)), Number: new(7), Title: new("t")}}
	if diff := cmp.Diff(want, issues); diff != "" {
		t.Errorf("Issues.ListRelatedIssues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListRelatedIssues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.ListRelatedIssues(ctx, "\n", "\n", -1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.ListRelatedIssues(ctx, "o", "r", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_AddRelatedIssue(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RelatedIssueRequest{IssueID: 42}

	mux.HandleFunc("/repos/o/r/issues/1/relates_to", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"issue_id":42}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":42,"number":7,"title":"t"}`)
	})

	ctx := t.Context()
	issue, _, err := client.Issues.AddRelatedIssue(ctx, "o", "r", 1, input)
	if err != nil {
		t.Errorf("Issues.AddRelatedIssue returned error: %v", err)
	}

	want := &Issue{ID: new(int64(42)), Number: new(7), Title: new("t")}
	if diff := cmp.Diff(want, issue); diff != "" {
		t.Errorf("Issues.AddRelatedIssue mismatch (-want +got):\n%v", diff)
	}

	const methodName = "AddRelatedIssue"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.AddRelatedIssue(ctx, "\n", "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.AddRelatedIssue(ctx, "o", "r", 1, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_RemoveRelatedIssue(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/relates_to/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		fmt.Fprint(w, `{"id":42,"number":7,"title":"t"}`)
	})

	ctx := t.Context()
	issue, _, err := client.Issues.RemoveRelatedIssue(ctx, "o", "r", 1, 42)
	if err != nil {
		t.Errorf("Issues.RemoveRelatedIssue returned error: %v", err)
	}

	want := &Issue{ID: new(int64(42)), Number: new(7), Title: new("t")}
	if diff := cmp.Diff(want, issue); diff != "" {
		t.Errorf("Issues.RemoveRelatedIssue mismatch (-want +got):\n%v", diff)
	}

	const methodName = "RemoveRelatedIssue"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.RemoveRelatedIssue(ctx, "\n", "\n", -1, 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.RemoveRelatedIssue(ctx, "o", "r", 1, 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
