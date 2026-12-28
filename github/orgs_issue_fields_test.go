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

func TestOrganizationsService_ListIssueFields(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/issue-fields", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[
		{
			"id": 512,
			"node_id": "IFSS_kwDNAd3NAgA",
			"name": "Priority",
			"description": "Level of importance",
			"data_type": "single_select",
			"visibility": "organization_members_only",
			"options": [
				{
					"id": 1,
					"name": "High",
					"description": "Do this first",
					"color": "red",
					"priority": 1,
					"created_at": `+refTimeStr(1136178000)+`,
					"updated_at": `+refTimeStr(1136178001)+`
				}
			],
			"created_at": `+refTimeStr(1136178002)+`,
			"updated_at": `+refTimeStr(1136178003)+`
		},
		{
			"id": 513,
			"node_id": "IFN_kwDNAd3NAgE",
			"name": "Effort",
			"description": null,
			"data_type": "number",
			"visibility": "all",
			"options": null
		}
		]`)
	})

	ctx := t.Context()
	issueFields, _, err := client.Organizations.ListIssueFields(ctx, "o")
	if err != nil {
		t.Errorf("Organizations.ListIssueFields returned error: %v", err)
	}

	want := []*IssueField{
		{
			ID:          new(int64(512)),
			NodeID:      new("IFSS_kwDNAd3NAgA"),
			Name:        new("Priority"),
			Description: new("Level of importance"),
			DataType:    new("single_select"),
			Visibility:  new("organization_members_only"),
			Options: []*IssueFieldOption{
				{
					ID:          new(int64(1)),
					Name:        new("High"),
					Description: new("Do this first"),
					Color:       new("red"),
					Priority:    new(1),
					CreatedAt:   refTimestamp(1136178000),
					UpdatedAt:   refTimestamp(1136178001),
				},
			},
			CreatedAt: refTimestamp(1136178002),
			UpdatedAt: refTimestamp(1136178003),
		},
		{
			ID:         new(int64(513)),
			NodeID:     new("IFN_kwDNAd3NAgE"),
			Name:       new("Effort"),
			DataType:   new("number"),
			Visibility: new("all"),
		},
	}
	if diff := cmp.Diff(want, issueFields); diff != "" {
		t.Errorf("Organizations.ListIssueFields mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListIssueFields"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListIssueFields(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListIssueFields(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_CreateIssueField(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreateIssueFieldRequest{
		Name:        "Priority",
		Description: new("Level of importance"),
		DataType:    "single_select",
		Visibility:  new("restricted"),
		Options: []*IssueFieldOptionRequest{
			{Name: "High", Description: new("Do this first"), Color: "red", Priority: 1},
		},
	}

	mux.HandleFunc("/orgs/o/issue-fields", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{
			"name": "Priority",
			"description": "Level of importance",
			"data_type": "single_select",
			"visibility": "restricted",
			"options": [{"name": "High", "description": "Do this first", "color": "red", "priority": 1}]
		}`)
		fmt.Fprint(w, `{
			"id": 512,
			"node_id": "IFSS_kwDNAd3NAgA",
			"name": "Priority",
			"description": "Level of importance",
			"data_type": "single_select",
			"visibility": "organization_members_only",
			"options": [
				{
					"id": 1,
					"name": "High",
					"description": "Do this first",
					"color": "red",
					"priority": 1,
					"created_at": `+refTimeStr(1136178000)+`,
					"updated_at": `+refTimeStr(1136178001)+`
				}
			],
			"created_at": `+refTimeStr(1136178002)+`,
			"updated_at": `+refTimeStr(1136178003)+`
		}`)
	})

	ctx := t.Context()
	issueField, _, err := client.Organizations.CreateIssueField(ctx, "o", input)
	if err != nil {
		t.Errorf("Organizations.CreateIssueField returned error: %v", err)
	}

	want := &IssueField{
		ID:          new(int64(512)),
		NodeID:      new("IFSS_kwDNAd3NAgA"),
		Name:        new("Priority"),
		Description: new("Level of importance"),
		DataType:    new("single_select"),
		Visibility:  new("organization_members_only"),
		Options: []*IssueFieldOption{
			{
				ID:          new(int64(1)),
				Name:        new("High"),
				Description: new("Do this first"),
				Color:       new("red"),
				Priority:    new(1),
				CreatedAt:   refTimestamp(1136178000),
				UpdatedAt:   refTimestamp(1136178001),
			},
		},
		CreatedAt: refTimestamp(1136178002),
		UpdatedAt: refTimestamp(1136178003),
	}
	if diff := cmp.Diff(want, issueField); diff != "" {
		t.Errorf("Organizations.CreateIssueField mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateIssueField"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.CreateIssueField(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.CreateIssueField(ctx, "o", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_UpdateIssueField(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateIssueFieldRequest{
		Name:        new("Priority"),
		Description: new("Level of importance"),
		Visibility:  new("restricted"),
		Options: []*IssueFieldOptionRequest{
			{ID: new(int64(1)), Name: "High", Color: "red", Priority: 1},
			{Name: "Low", Color: "gray", Priority: 0},
		},
	}

	mux.HandleFunc("/orgs/o/issue-fields/512", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{
			"name": "Priority",
			"description": "Level of importance",
			"visibility": "restricted",
			"options": [
				{"id": 1, "name": "High", "color": "red", "priority": 1},
				{"name": "Low", "color": "gray", "priority": 0}
			]
		}`)
		fmt.Fprint(w, `{
			"id": 512,
			"node_id": "IFSS_kwDNAd3NAgA",
			"name": "Priority",
			"description": "Level of importance",
			"data_type": "single_select",
			"visibility": "organization_members_only",
			"options": [
				{
					"id": 1,
					"name": "High",
					"description": "Do this first",
					"color": "red",
					"priority": 1,
					"created_at": `+refTimeStr(1136178000)+`,
					"updated_at": `+refTimeStr(1136178001)+`
				}
			],
			"created_at": `+refTimeStr(1136178002)+`,
			"updated_at": `+refTimeStr(1136178003)+`
		}`)
	})

	ctx := t.Context()
	issueField, _, err := client.Organizations.UpdateIssueField(ctx, "o", 512, input)
	if err != nil {
		t.Errorf("Organizations.UpdateIssueField returned error: %v", err)
	}

	want := &IssueField{
		ID:          new(int64(512)),
		NodeID:      new("IFSS_kwDNAd3NAgA"),
		Name:        new("Priority"),
		Description: new("Level of importance"),
		DataType:    new("single_select"),
		Visibility:  new("organization_members_only"),
		Options: []*IssueFieldOption{
			{
				ID:          new(int64(1)),
				Name:        new("High"),
				Description: new("Do this first"),
				Color:       new("red"),
				Priority:    new(1),
				CreatedAt:   refTimestamp(1136178000),
				UpdatedAt:   refTimestamp(1136178001),
			},
		},
		CreatedAt: refTimestamp(1136178002),
		UpdatedAt: refTimestamp(1136178003),
	}
	if diff := cmp.Diff(want, issueField); diff != "" {
		t.Errorf("Organizations.UpdateIssueField mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateIssueField"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.UpdateIssueField(ctx, "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.UpdateIssueField(ctx, "o", 512, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_DeleteIssueField(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/issue-fields/512", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.DeleteIssueField(ctx, "o", 512)
	if err != nil {
		t.Errorf("Organizations.DeleteIssueField returned error: %v", err)
	}

	const methodName = "DeleteIssueField"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.DeleteIssueField(ctx, "\n", -1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.DeleteIssueField(ctx, "o", 512)
	})
}

func TestOrganizationsService_UpdateIssueField_Options(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		options []*IssueFieldOptionRequest
		want    string
	}{
		{name: "nil", options: nil, want: `{"name":"Priority"}`},
		{name: "empty", options: []*IssueFieldOptionRequest{}, want: `{"name":"Priority","options":[]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client, mux, _ := setup(t)

			mux.HandleFunc("/orgs/o/issue-fields/512", func(w http.ResponseWriter, r *http.Request) {
				testMethod(t, r, "PATCH")
				testJSONBodyRaw(t, r, tt.want)
				fmt.Fprint(w, `{"id": 512}`)
			})

			input := UpdateIssueFieldRequest{Name: new("Priority"), Options: tt.options}
			if _, _, err := client.Organizations.UpdateIssueField(t.Context(), "o", 512, input); err != nil {
				t.Errorf("Organizations.UpdateIssueField returned error: %v", err)
			}
		})
	}
}
