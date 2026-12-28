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

func TestIssuesService_ListFieldValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2"})
		fmt.Fprint(w, `[
			{
				"issue_field_id": 1,
				"issue_field_name": "DRI",
				"node_id": "IFT_GDKND",
				"data_type": "text",
				"value": "octocat"
			},
			{
				"issue_field_id": 5,
				"issue_field_name": "Labels",
				"node_id": "IFMS_LABELS",
				"data_type": "multi_select",
				"value": "Frontend,Backend",
				"multi_select_options": [
					{"id": 1, "name": "Frontend", "color": "blue"},
					{"id": 2, "name": "Backend", "color": "green"}
				]
			}
		]`)
	})

	opts := &ListOptions{Page: 2}
	ctx := t.Context()
	got, _, err := client.Issues.ListFieldValues(ctx, "o", "r", 1, opts)
	if err != nil {
		t.Errorf("Issues.ListFieldValues returned error: %v", err)
	}

	want := []*IssueFieldValue{
		{
			IssueFieldID:   1,
			IssueFieldName: new("DRI"),
			NodeID:         "IFT_GDKND",
			DataType:       "text",
			Value:          "octocat",
		},
		{
			IssueFieldID:   5,
			IssueFieldName: new("Labels"),
			NodeID:         "IFMS_LABELS",
			DataType:       "multi_select",
			Value:          "Frontend,Backend",
			MultiSelectOptions: []*IssueFieldValueMultiSelectOption{
				{ID: 1, Name: "Frontend", Color: "blue"},
				{ID: 2, Name: "Backend", Color: "green"},
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Issues.ListFieldValues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListFieldValues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.ListFieldValues(ctx, "\n", "\n", -1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.ListFieldValues(ctx, "o", "r", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_AddFieldValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := IssueFieldValuesRequest{
		IssueFieldValues: []*IssueRequestFieldValue{
			{FieldID: 2, Value: "High"},
			{FieldID: 5, Value: []string{"Frontend", "Backend"}},
		},
	}

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `[{
			"issue_field_id": 2,
			"node_id": "IFSS_SADMS",
			"data_type": "single_select",
			"value": 1,
			"single_select_option": {"id": 1, "name": "High", "color": "red"}
		}]`)
	})

	ctx := t.Context()
	got, _, err := client.Issues.AddFieldValues(ctx, "o", "r", 1, input)
	if err != nil {
		t.Errorf("Issues.AddFieldValues returned error: %v", err)
	}

	want := []*IssueFieldValue{{
		IssueFieldID:       2,
		NodeID:             "IFSS_SADMS",
		DataType:           "single_select",
		Value:              1.0,
		SingleSelectOption: &IssueFieldValueSingleSelectOption{ID: 1, Name: "High", Color: "red"},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Issues.AddFieldValues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "AddFieldValues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.AddFieldValues(ctx, "\n", "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.AddFieldValues(ctx, "o", "r", 1, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_SetFieldValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := IssueFieldValuesRequest{
		IssueFieldValues: []*IssueRequestFieldValue{{FieldID: 3, Value: 42}},
	}

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `[{"issue_field_id":3,"node_id":"IFN_POINTS","data_type":"number","value":42}]`)
	})

	ctx := t.Context()
	got, _, err := client.Issues.SetFieldValues(ctx, "o", "r", 1, input)
	if err != nil {
		t.Errorf("Issues.SetFieldValues returned error: %v", err)
	}

	want := []*IssueFieldValue{{IssueFieldID: 3, NodeID: "IFN_POINTS", DataType: "number", Value: 42.0}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Issues.SetFieldValues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "SetFieldValues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.SetFieldValues(ctx, "\n", "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.SetFieldValues(ctx, "o", "r", 1, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_SetFieldValues_clear(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"issue_field_values":[]}`)
		fmt.Fprint(w, `[]`)
	})

	body := IssueFieldValuesRequest{IssueFieldValues: []*IssueRequestFieldValue{}}
	got, _, err := client.Issues.SetFieldValues(t.Context(), "o", "r", 1, body)
	if err != nil {
		t.Errorf("Issues.SetFieldValues returned error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Issues.SetFieldValues returned %+v, want no values", got)
	}
}

func TestIssuesService_DeleteFieldValue(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values/3", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Issues.DeleteFieldValue(ctx, "o", "r", 1, 3)
	if err != nil {
		t.Errorf("Issues.DeleteFieldValue returned error: %v", err)
	}

	const methodName = "DeleteFieldValue"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Issues.DeleteFieldValue(ctx, "\n", "\n", -1, -1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Issues.DeleteFieldValue(ctx, "o", "r", 1, 3)
	})
}
