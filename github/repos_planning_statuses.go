// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// ListPlanningStatuses lists the statuses that an issue of a repository can have, in display order.
// It returns a 404 Not Found if issue statuses aren't available in the repository.
// Issue statuses are in public preview and subject to change.
//
// GitHub API docs: https://docs.github.com/rest/repos/planning-statuses?apiVersion=2022-11-28#list-planning-statuses-for-a-repository
//
//meta:operation GET /repos/{owner}/{repo}/planning-statuses
func (s *RepositoriesService) ListPlanningStatuses(ctx context.Context, owner, repo string) ([]*PlanningStatus, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/planning-statuses", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var statuses []*PlanningStatus
	resp, err := s.client.Do(req, &statuses)
	if err != nil {
		return nil, resp, err
	}

	return statuses, resp, nil
}
