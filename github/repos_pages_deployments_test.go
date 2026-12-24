// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRepositoriesService_CreatePagesDeployment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreatePagesDeploymentRequest{
		ArtifactID:        new(int64(11)),
		Environment:       new("github-pages"),
		PagesBuildVersion: "v",
		OIDCToken:         "token",
	}

	mux.HandleFunc("/repos/o/r/pages/deployments", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"artifact_id":11,"environment":"github-pages","pages_build_version":"v","oidc_token":"token"}`)
		fmt.Fprint(w, `{"id":"4fd754f","status_url":"s","page_url":"p","preview_url":"pre"}`)
	})

	ctx := t.Context()
	deployment, _, err := client.Repositories.CreatePagesDeployment(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Repositories.CreatePagesDeployment returned error: %v", err)
	}

	want := &PagesDeployment{ID: "4fd754f", StatusURL: "s", PageURL: "p", PreviewURL: new("pre")}
	if diff := cmp.Diff(want, deployment); diff != "" {
		t.Errorf("Repositories.CreatePagesDeployment mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreatePagesDeployment"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.CreatePagesDeployment(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.CreatePagesDeployment(ctx, "o", "r", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestPagesDeployment_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		data    string
		want    PagesDeployment
		wantErr bool
	}{
		"string ID":    {data: `{"id":"4fd754f","status_url":"s","page_url":"p"}`, want: PagesDeployment{ID: "4fd754f", StatusURL: "s", PageURL: "p"}},
		"number ID":    {data: `{"id":9007199254740993,"status_url":"s","page_url":"p"}`, want: PagesDeployment{ID: "9007199254740993", StatusURL: "s", PageURL: "p"}},
		"null ID":      {data: `{"id":null,"status_url":"s"}`, want: PagesDeployment{StatusURL: "s"}},
		"no ID":        {data: `{"status_url":"s"}`, want: PagesDeployment{StatusURL: "s"}},
		"invalid ID":   {data: `{"id":{}}`, wantErr: true},
		"invalid type": {data: `[]`, wantErr: true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got PagesDeployment
			err := json.Unmarshal([]byte(tt.data), &got)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Unmarshal error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Unmarshal mismatch (-want +got):\n%v", diff)
			}
		})
	}
}

func TestRepositoriesService_GetPagesDeploymentStatus(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/pages/deployments/4fd754f", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"status":"succeed"}`)
	})

	ctx := t.Context()
	status, _, err := client.Repositories.GetPagesDeploymentStatus(ctx, "o", "r", "4fd754f")
	if err != nil {
		t.Errorf("Repositories.GetPagesDeploymentStatus returned error: %v", err)
	}

	want := &PagesDeploymentStatus{Status: new("succeed")}
	if diff := cmp.Diff(want, status); diff != "" {
		t.Errorf("Repositories.GetPagesDeploymentStatus mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetPagesDeploymentStatus"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.GetPagesDeploymentStatus(ctx, "\n", "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.GetPagesDeploymentStatus(ctx, "o", "r", "4fd754f")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestRepositoriesService_CancelPagesDeployment(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/pages/deployments/4fd754f/cancel", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Repositories.CancelPagesDeployment(ctx, "o", "r", "4fd754f")
	if err != nil {
		t.Errorf("Repositories.CancelPagesDeployment returned error: %v", err)
	}

	const methodName = "CancelPagesDeployment"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Repositories.CancelPagesDeployment(ctx, "\n", "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Repositories.CancelPagesDeployment(ctx, "o", "r", "4fd754f")
	})
}
