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

func TestRepositoriesService_ListRuleSuites(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/rulesets/rule-suites", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{
			"ref":               "refs/heads/main",
			"time_period":       "week",
			"actor_name":        "octocat",
			"rule_suite_result": "fail",
			"evaluate_status":   "evaluate",
			"page":              "2",
			"per_page":          "30",
		})
		fmt.Fprint(w, `[{
			"id": 21,
			"actor_id": 12,
			"actor_name": "octocat",
			"before_sha": "893f768e172fb1bc9c5d6f3dd48557e45f14e01d",
			"after_sha": "dedd88641a362b6b4ea872da4847d6131a164d01",
			"ref": "refs/heads/i-see-everything",
			"repository_id": 404,
			"repository_name": "r",
			"pushed_at": `+referenceTimeStr+`,
			"result": "bypass",
			"evaluation_result": "fail"
		}]`)
	})

	ctx := t.Context()
	opts := &RepositoryListRuleSuitesOptions{
		Ref:             "refs/heads/main",
		TimePeriod:      "week",
		ActorName:       "octocat",
		RuleSuiteResult: "fail",
		EvaluateStatus:  "evaluate",
		ListOptions:     ListOptions{Page: 2, PerPage: 30},
	}
	ruleSuites, _, err := client.Repositories.ListRuleSuites(ctx, "o", "r", opts)
	if err != nil {
		t.Errorf("Repositories.ListRuleSuites returned error: %v", err)
	}

	want := []*RuleSuite{{
		ID:               new(int64(21)),
		ActorID:          new(int64(12)),
		ActorName:        new("octocat"),
		BeforeSHA:        new("893f768e172fb1bc9c5d6f3dd48557e45f14e01d"),
		AfterSHA:         new("dedd88641a362b6b4ea872da4847d6131a164d01"),
		Ref:              new("refs/heads/i-see-everything"),
		RepositoryID:     new(int64(404)),
		RepositoryName:   new("r"),
		PushedAt:         &referenceTimestamp,
		Result:           new("bypass"),
		EvaluationResult: new("fail"),
	}}
	if !cmp.Equal(ruleSuites, want) {
		t.Errorf("Repositories.ListRuleSuites returned %+v, want %+v", ruleSuites, want)
	}

	const methodName = "ListRuleSuites"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.ListRuleSuites(ctx, "\n", "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.ListRuleSuites(ctx, "o", "r", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestRepositoriesService_GetRuleSuite(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/rulesets/rule-suites/21", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"include_metadata": "true"})
		fmt.Fprint(w, `{
			"id": 21,
			"actor_id": 12,
			"actor_name": "octocat",
			"ref": "refs/heads/i-see-everything",
			"repository_id": 404,
			"repository_name": "r",
			"pushed_at": `+referenceTimeStr+`,
			"result": "bypass",
			"evaluation_result": "fail",
			"rule_evaluations": [{
				"rule_source": {"type": "ruleset", "id": 2, "name": "Author email must be a GitHub email address"},
				"enforcement": "active",
				"result": "pass",
				"rule_type": "commit_author_email_pattern",
				"details": "Commit author email is valid"
			}]
		}`)
	})

	ctx := t.Context()
	opts := &GetRuleSuiteOptions{IncludeMetadata: true}
	ruleSuite, _, err := client.Repositories.GetRuleSuite(ctx, "o", "r", 21, opts)
	if err != nil {
		t.Errorf("Repositories.GetRuleSuite returned error: %v", err)
	}

	want := &RuleSuite{
		ID:               new(int64(21)),
		ActorID:          new(int64(12)),
		ActorName:        new("octocat"),
		Ref:              new("refs/heads/i-see-everything"),
		RepositoryID:     new(int64(404)),
		RepositoryName:   new("r"),
		PushedAt:         &referenceTimestamp,
		Result:           new("bypass"),
		EvaluationResult: new("fail"),
		RuleEvaluations: []*RuleEvaluation{{
			RuleSource: &RuleEvaluationSource{
				Type: new("ruleset"),
				ID:   new(int64(2)),
				Name: new("Author email must be a GitHub email address"),
			},
			Enforcement: new("active"),
			Result:      new("pass"),
			RuleType:    new("commit_author_email_pattern"),
			Details:     new("Commit author email is valid"),
		}},
	}
	if !cmp.Equal(ruleSuite, want) {
		t.Errorf("Repositories.GetRuleSuite returned %+v, want %+v", ruleSuite, want)
	}

	const methodName = "GetRuleSuite"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.GetRuleSuite(ctx, "\n", "\n", -1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.GetRuleSuite(ctx, "o", "r", 21, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
