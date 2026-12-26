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

func TestDependencyGraphService_CompareDependencies(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	opts := &CompareDependenciesOptions{Name: "sub/go.mod"}

	mux.HandleFunc("/repos/o/r/dependency-graph/compare/{basehead}", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		if got, want := r.PathValue("basehead"), "main...feature/a"; got != want {
			t.Errorf("basehead = %q, want %q", got, want)
		}
		testFormValues(t, r, values{"name": "sub/go.mod"})
		fmt.Fprint(w, `[
			{
				"change_type": "removed",
				"manifest": "sub/go.mod",
				"ecosystem": "gomod",
				"name": "example.com/a",
				"version": "1.0.0",
				"package_url": "pkg:golang/example.com/a@1.0.0",
				"license": "MIT",
				"source_repository_url": "https://example.com/a",
				"vulnerabilities": [{"severity":"critical","advisory_ghsa_id":"GHSA-1","advisory_summary":"s","advisory_url":"u"}],
				"scope": "runtime"
			},
			{
				"change_type": "added",
				"manifest": "sub/go.mod",
				"ecosystem": "gomod",
				"name": "example.com/b",
				"version": "2.0.0",
				"package_url": null,
				"license": null,
				"source_repository_url": null,
				"vulnerabilities": [],
				"scope": "unknown"
			}
		]`)
	})

	ctx := t.Context()
	got, _, err := client.DependencyGraph.CompareDependencies(ctx, "o", "r", "main", "feature/a", opts)
	if err != nil {
		t.Errorf("DependencyGraph.CompareDependencies returned error: %v", err)
	}

	want := []*DependencyChange{
		{
			ChangeType:          "removed",
			Manifest:            "sub/go.mod",
			Ecosystem:           "gomod",
			Name:                "example.com/a",
			Version:             "1.0.0",
			PackageURL:          new("pkg:golang/example.com/a@1.0.0"),
			License:             new("MIT"),
			SourceRepositoryURL: new("https://example.com/a"),
			Vulnerabilities: []*DependencyChangeVulnerability{
				{Severity: "critical", AdvisoryGHSAID: "GHSA-1", AdvisorySummary: "s", AdvisoryURL: "u"},
			},
			Scope: "runtime",
		},
		{
			ChangeType:      "added",
			Manifest:        "sub/go.mod",
			Ecosystem:       "gomod",
			Name:            "example.com/b",
			Version:         "2.0.0",
			Vulnerabilities: []*DependencyChangeVulnerability{},
			Scope:           "unknown",
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("DependencyGraph.CompareDependencies mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CompareDependencies"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.DependencyGraph.CompareDependencies(ctx, "\n", "\n", "\n", "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.DependencyGraph.CompareDependencies(ctx, "o", "r", "main", "feature/a", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
