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

func TestDependabotService_ListOrgRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "35"})
		fmt.Fprint(w, `{
			"default_level": "internal",
			"accessible_repositories": [{"id": 1, "name": "r", "full_name": "o/r", "private": true}]
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.ListOrgRepositoryAccess(ctx, "o", &ListOptions{Page: 2, PerPage: 35})
	if err != nil {
		t.Errorf("Dependabot.ListOrgRepositoryAccess returned error: %v", err)
	}

	want := &DependabotRepositoryAccess{
		DefaultLevel: new("internal"),
		AccessibleRepositories: []*Repository{
			{ID: new(int64(1)), Name: new("r"), FullName: new("o/r"), Private: new(true)},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.ListOrgRepositoryAccess mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListOrgRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.ListOrgRepositoryAccess(ctx, "\n", &ListOptions{Page: 1})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.ListOrgRepositoryAccess(ctx, "o", &ListOptions{Page: 2, PerPage: 35})
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_UpdateOrgRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateDependabotRepositoryAccessRequest{RepositoryIDsToAdd: []int64{123, 456}, RepositoryIDsToRemove: []int64{789}}

	mux.HandleFunc("/orgs/o/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"repository_ids_to_add": [123, 456], "repository_ids_to_remove": [789]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.UpdateOrgRepositoryAccess(ctx, "o", input)
	if err != nil {
		t.Errorf("Dependabot.UpdateOrgRepositoryAccess returned error: %v", err)
	}

	const methodName = "UpdateOrgRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.UpdateOrgRepositoryAccess(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.UpdateOrgRepositoryAccess(ctx, "o", input)
	})
}

func TestDependabotService_SetOrgRepositoryAccessDefaultLevel(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := SetDependabotRepositoryAccessDefaultLevelRequest{DefaultLevel: "internal"}

	mux.HandleFunc("/orgs/o/dependabot/repository-access/default-level", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"default_level": "internal"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.SetOrgRepositoryAccessDefaultLevel(ctx, "o", input)
	if err != nil {
		t.Errorf("Dependabot.SetOrgRepositoryAccessDefaultLevel returned error: %v", err)
	}

	const methodName = "SetOrgRepositoryAccessDefaultLevel"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.SetOrgRepositoryAccessDefaultLevel(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.SetOrgRepositoryAccessDefaultLevel(ctx, "o", input)
	})
}

func TestDependabotService_ListEnterpriseRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "35"})
		fmt.Fprint(w, `{
			"default_level": "internal",
			"accessible_repositories": [{"id": 1, "name": "r", "full_name": "o/r", "private": true}]
		}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.ListEnterpriseRepositoryAccess(ctx, "e", &ListOptions{Page: 2, PerPage: 35})
	if err != nil {
		t.Errorf("Dependabot.ListEnterpriseRepositoryAccess returned error: %v", err)
	}

	want := &DependabotRepositoryAccess{
		DefaultLevel: new("internal"),
		AccessibleRepositories: []*Repository{
			{ID: new(int64(1)), Name: new("r"), FullName: new("o/r"), Private: new(true)},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.ListEnterpriseRepositoryAccess mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListEnterpriseRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.ListEnterpriseRepositoryAccess(ctx, "\n", &ListOptions{Page: 1})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.ListEnterpriseRepositoryAccess(ctx, "e", &ListOptions{Page: 2, PerPage: 35})
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_UpdateEnterpriseRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateDependabotRepositoryAccessRequest{RepositoryIDsToAdd: []int64{123, 456}, RepositoryIDsToRemove: []int64{789}}

	mux.HandleFunc("/enterprises/e/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"repository_ids_to_add": [123, 456], "repository_ids_to_remove": [789]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.UpdateEnterpriseRepositoryAccess(ctx, "e", input)
	if err != nil {
		t.Errorf("Dependabot.UpdateEnterpriseRepositoryAccess returned error: %v", err)
	}

	const methodName = "UpdateEnterpriseRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.UpdateEnterpriseRepositoryAccess(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.UpdateEnterpriseRepositoryAccess(ctx, "e", input)
	})
}

func TestDependabotService_SetEnterpriseRepositoryAccessDefaultLevel(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := SetDependabotRepositoryAccessDefaultLevelRequest{DefaultLevel: "internal"}

	mux.HandleFunc("/enterprises/e/dependabot/repository-access/default-level", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"default_level": "internal"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.SetEnterpriseRepositoryAccessDefaultLevel(ctx, "e", input)
	if err != nil {
		t.Errorf("Dependabot.SetEnterpriseRepositoryAccessDefaultLevel returned error: %v", err)
	}

	const methodName = "SetEnterpriseRepositoryAccessDefaultLevel"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.SetEnterpriseRepositoryAccessDefaultLevel(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.SetEnterpriseRepositoryAccessDefaultLevel(ctx, "e", input)
	})
}
