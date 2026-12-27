// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// ListIssueTypes lists the enabled issue types that a repository inherits from its owner.
//
// GitHub API docs: https://docs.github.com/rest/repos/issue-types?apiVersion=2022-11-28#list-issue-types-for-a-repository
//
//meta:operation GET /repos/{owner}/{repo}/issue-types
func (s *RepositoriesService) ListIssueTypes(ctx context.Context, owner, repo string) ([]*IssueType, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/issue-types", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var issueTypes []*IssueType
	resp, err := s.client.Do(req, &issueTypes)
	if err != nil {
		return nil, resp, err
	}

	return issueTypes, resp, nil
}
