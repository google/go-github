// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// RepositoryListRuleSuitesOptions specifies the optional parameters to the
// RepositoriesService.ListRuleSuites method.
type RepositoryListRuleSuitesOptions struct {
	// Ref filters rule suites by the name of the ref, which cannot contain wildcard characters.
	// Prefix it with "refs/heads/" to limit to branches or "refs/tags/" to limit to tags.
	Ref string `url:"ref,omitempty"`

	// TimePeriod filters rule suites by the time period in which they occurred.
	// Can be one of: "hour", "day", "week", "month". Default: "day".
	TimePeriod string `url:"time_period,omitempty"`

	// ActorName filters rule suites by the handle of the user who triggered them.
	ActorName string `url:"actor_name,omitempty"`

	// RuleSuiteResult filters rule suites by their result.
	// Can be one of: "pass", "fail", "bypass", "all". Default: "all".
	RuleSuiteResult string `url:"rule_suite_result,omitempty"`

	// EvaluateStatus filters rule suites by the evaluate status of the rulesets that produced them.
	// Can be one of: "all", "active", "evaluate". Default: "all".
	EvaluateStatus string `url:"evaluate_status,omitempty"`

	ListOptions
}

// ListRuleSuites lists the rule suites for a repository.
//
// GitHub API docs: https://docs.github.com/rest/repos/rule-suites?apiVersion=2022-11-28#list-repository-rule-suites
//
//meta:operation GET /repos/{owner}/{repo}/rulesets/rule-suites
func (s *RepositoriesService) ListRuleSuites(ctx context.Context, owner, repo string, opts *RepositoryListRuleSuitesOptions) ([]*RuleSuite, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/rulesets/rule-suites", owner, repo)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var ruleSuites []*RuleSuite
	resp, err := s.client.Do(req, &ruleSuites)
	if err != nil {
		return nil, resp, err
	}

	return ruleSuites, resp, nil
}

// GetRuleSuite gets a rule suite for a repository.
//
// GitHub API docs: https://docs.github.com/rest/repos/rule-suites?apiVersion=2022-11-28#get-a-repository-rule-suite
//
//meta:operation GET /repos/{owner}/{repo}/rulesets/rule-suites/{rule_suite_id}
func (s *RepositoriesService) GetRuleSuite(ctx context.Context, owner, repo string, ruleSuiteID int64, opts *GetRuleSuiteOptions) (*RuleSuite, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/rulesets/rule-suites/%v", owner, repo, ruleSuiteID)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var ruleSuite *RuleSuite
	resp, err := s.client.Do(req, &ruleSuite)
	if err != nil {
		return nil, resp, err
	}

	return ruleSuite, resp, nil
}
