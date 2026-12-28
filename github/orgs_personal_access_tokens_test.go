// Copyright 2023 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestOrganizationsService_ListFineGrainedPersonalAccessTokens(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testPlainBody(t, r, "")
		testFormValuesList(t, r, url.Values{
			"per_page":  {"2"},
			"page":      {"2"},
			"sort":      {"created_at"},
			"direction": {"desc"},
			"owner[]":   {"octocat", "octodog", "otherbot"},
		})

		fmt.Fprint(w, `
		[
			{
				"id": 25381,
				"owner": {
					"login": "octocat",
					"id": 1,
					"node_id": "MDQ6VXNlcjE=",
					"avatar_url": "https://github.com/images/error/octocat_happy.gif",
					"gravatar_id": "",
					"url": "https://api.github.com/users/octocat",
					"html_url": "https://github.com/octocat",
					"followers_url": "https://api.github.com/users/octocat/followers",
					"following_url": "https://api.github.com/users/octocat/following{/other_user}",
					"gists_url": "https://api.github.com/users/octocat/gists{/gist_id}",
					"starred_url": "https://api.github.com/users/octocat/starred{/owner}{/repo}",
					"subscriptions_url": "https://api.github.com/users/octocat/subscriptions",
					"organizations_url": "https://api.github.com/users/octocat/orgs",
					"repos_url": "https://api.github.com/users/octocat/repos",
					"events_url": "https://api.github.com/users/octocat/events{/privacy}",
					"received_events_url": "https://api.github.com/users/octocat/received_events",
					"type": "User",
					"site_admin": false
				},
				"repository_selection": "all",
				"repositories_url": "https://api.github.com/organizations/652551/personal-access-tokens/25381/repositories",
				"permissions": {
					"organization": {
						"members": "read"
					},
					"repository": {
						"metadata": "read"
					}
				},
				"access_granted_at": `+refTimeStr(1136178000)+`,
				"token_expired": false,
				"token_expires_at": `+refTimeStr(1136178001)+`,
				"token_last_used_at": null
			}
		]`)
	})

	opts := &ListFineGrainedPATOptions{
		ListOptions: ListOptions{Page: 2, PerPage: 2},
		Sort:        "created_at",
		Direction:   "desc",
		Owner:       []string{"octocat", "octodog", "otherbot"},
	}
	ctx := t.Context()
	tokens, resp, err := client.Organizations.ListFineGrainedPersonalAccessTokens(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokens returned error: %v", err)
	}

	want := []*PersonalAccessToken{
		{
			ID: new(int64(25381)),
			Owner: &User{
				Login:             new("octocat"),
				ID:                new(int64(1)),
				NodeID:            new("MDQ6VXNlcjE="),
				AvatarURL:         new("https://github.com/images/error/octocat_happy.gif"),
				GravatarID:        new(""),
				URL:               new("https://api.github.com/users/octocat"),
				HTMLURL:           new("https://github.com/octocat"),
				FollowersURL:      new("https://api.github.com/users/octocat/followers"),
				FollowingURL:      new("https://api.github.com/users/octocat/following{/other_user}"),
				GistsURL:          new("https://api.github.com/users/octocat/gists{/gist_id}"),
				StarredURL:        new("https://api.github.com/users/octocat/starred{/owner}{/repo}"),
				SubscriptionsURL:  new("https://api.github.com/users/octocat/subscriptions"),
				OrganizationsURL:  new("https://api.github.com/users/octocat/orgs"),
				ReposURL:          new("https://api.github.com/users/octocat/repos"),
				EventsURL:         new("https://api.github.com/users/octocat/events{/privacy}"),
				ReceivedEventsURL: new("https://api.github.com/users/octocat/received_events"),
				Type:              new("User"),
				SiteAdmin:         new(false),
			},
			RepositorySelection: new("all"),
			RepositoriesURL:     new("https://api.github.com/organizations/652551/personal-access-tokens/25381/repositories"),
			Permissions: &PersonalAccessTokenPermissions{
				Org:  map[string]string{"members": "read"},
				Repo: map[string]string{"metadata": "read"},
			},
			AccessGrantedAt: refTimestamp(1136178000),
			TokenExpired:    new(false),
			TokenExpiresAt:  refTimestamp(1136178001),
			TokenLastUsedAt: nil,
		},
	}
	if !cmp.Equal(tokens, want) {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokens returned %+v, want %+v", tokens, want)
	}

	if resp == nil {
		t.Error("Organizations.ListFineGrainedPersonalAccessTokens returned nil response")
	}

	const methodName = "ListFineGrainedPersonalAccessTokens"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListFineGrainedPersonalAccessTokens(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListFineGrainedPersonalAccessTokens(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListFineGrainedPersonalAccessTokens_nilOptions(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{})

		fmt.Fprint(w, `[{"id": 1}]`)
	})

	got, _, err := client.Organizations.ListFineGrainedPersonalAccessTokens(t.Context(), "o", nil)
	if err != nil {
		t.Fatalf("Organizations.ListFineGrainedPersonalAccessTokens returned error: %v", err)
	}

	want := []*PersonalAccessToken{{ID: new(int64(1))}}
	if !cmp.Equal(got, want) {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokens returned %+v, want %+v", got, want)
	}
}

func TestOrganizationsService_ListFineGrainedPersonalAccessTokens_ownerOnly(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"owner[]": "octocat"})

		fmt.Fprint(w, "[]")
	})

	opts := &ListFineGrainedPATOptions{Owner: []string{"octocat"}}
	ctx := t.Context()
	_, _, err := client.Organizations.ListFineGrainedPersonalAccessTokens(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokens returned error: %v", err)
	}
}

func TestOrganizationsService_ListFineGrainedPersonalAccessTokenRequests(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-token-requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testPlainBody(t, r, "")
		testFormValuesList(t, r, url.Values{
			"per_page":   {"2"},
			"page":       {"2"},
			"sort":       {"created_at"},
			"direction":  {"desc"},
			"owner[]":    {"octocat", "octodog"},
			"token_id[]": {"11579703", "11579704"},
		})

		fmt.Fprint(w, `[
			{
				"id": 1848980,
				"reason": null,
				"owner": {
					"login": "octocat",
					"id": 1,
					"node_id": "MDQ6VXNlcjE=",
					"avatar_url": "https://github.com/images/error/octocat_happy.gif",
					"gravatar_id": "",
					"url": "https://api.github.com/users/octocat",
					"html_url": "https://github.com/octocat",
					"followers_url": "https://api.github.com/users/octocat/followers",
					"following_url": "https://api.github.com/users/octocat/following{/other_user}",
					"gists_url": "https://api.github.com/users/octocat/gists{/gist_id}",
					"starred_url": "https://api.github.com/users/octocat/starred{/owner}{/repo}",
					"subscriptions_url": "https://api.github.com/users/octocat/subscriptions",
					"organizations_url": "https://api.github.com/users/octocat/orgs",
					"repos_url": "https://api.github.com/users/octocat/repos",
					"events_url": "https://api.github.com/users/octocat/events{/privacy}",
					"received_events_url": "https://api.github.com/users/octocat/received_events",
					"type": "User",
					"site_admin": false
				},
				"repository_selection": "all",
				"repositories_url": "https://api.github.com/organizations/135028681/personal-access-token-requests/1848980/repositories",
				"permissions": {
					"repository": {
						"metadata": "read"
					}
				},
				"created_at": `+refTimeStr(1136178000)+`,
				"token_id": 11579703,
				"token_name": "testFineGrained",
				"token_expired": false,
				"token_expires_at": `+refTimeStr(1136178001)+`,
				"token_last_used_at": null
			}
		]`)
	})

	opts := &ListFineGrainedPATOptions{
		ListOptions: ListOptions{Page: 2, PerPage: 2},
		Sort:        "created_at",
		Direction:   "desc",
		Owner:       []string{"octocat", "octodog"},
		TokenID:     []int64{11579703, 11579704},
	}
	ctx := t.Context()
	requests, resp, err := client.Organizations.ListFineGrainedPersonalAccessTokenRequests(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokenRequests returned error: %v", err)
	}

	want := []*FineGrainedPersonalAccessTokenRequest{
		{
			ID:     1848980,
			Reason: "",
			Owner: User{
				Login:             new("octocat"),
				ID:                new(int64(1)),
				NodeID:            new("MDQ6VXNlcjE="),
				AvatarURL:         new("https://github.com/images/error/octocat_happy.gif"),
				GravatarID:        new(""),
				URL:               new("https://api.github.com/users/octocat"),
				HTMLURL:           new("https://github.com/octocat"),
				FollowersURL:      new("https://api.github.com/users/octocat/followers"),
				FollowingURL:      new("https://api.github.com/users/octocat/following{/other_user}"),
				GistsURL:          new("https://api.github.com/users/octocat/gists{/gist_id}"),
				StarredURL:        new("https://api.github.com/users/octocat/starred{/owner}{/repo}"),
				SubscriptionsURL:  new("https://api.github.com/users/octocat/subscriptions"),
				OrganizationsURL:  new("https://api.github.com/users/octocat/orgs"),
				ReposURL:          new("https://api.github.com/users/octocat/repos"),
				EventsURL:         new("https://api.github.com/users/octocat/events{/privacy}"),
				ReceivedEventsURL: new("https://api.github.com/users/octocat/received_events"),
				Type:              new("User"),
				SiteAdmin:         new(false),
			},
			RepositorySelection: "all",
			RepositoriesURL:     "https://api.github.com/organizations/135028681/personal-access-token-requests/1848980/repositories",
			Permissions: PersonalAccessTokenPermissions{
				Repo: map[string]string{"metadata": "read"},
			},
			CreatedAt:       refTimestamp(1136178000),
			TokenID:         11579703,
			TokenName:       "testFineGrained",
			TokenExpired:    false,
			TokenExpiresAt:  refTimestamp(1136178001),
			TokenLastUsedAt: nil,
		},
	}
	if !cmp.Equal(requests, want) {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokenRequests returned %+v, want %+v", requests, want)
	}

	if resp == nil {
		t.Error("Organizations.ListFineGrainedPersonalAccessTokenRequests returned nil response")
	}

	const methodName = "ListFineGrainedPersonalAccessTokenRequests"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListFineGrainedPersonalAccessTokenRequests(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListFineGrainedPersonalAccessTokenRequests(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListFineGrainedPersonalAccessTokenRequests_ownerOnly(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-token-requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"owner[]": "octocat"})
		fmt.Fprint(w, "[]")
	})

	opts := &ListFineGrainedPATOptions{
		Owner: []string{"octocat"},
	}
	ctx := t.Context()
	_, _, err := client.Organizations.ListFineGrainedPersonalAccessTokenRequests(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokenRequests returned error: %v", err)
	}
}

func TestOrganizationsService_ListFineGrainedPersonalAccessTokenRequests_tokenIDOnly(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-token-requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"token_id[]": "11579703"})
		fmt.Fprint(w, "[]")
	})

	opts := &ListFineGrainedPATOptions{
		TokenID: []int64{11579703},
	}
	ctx := t.Context()
	_, _, err := client.Organizations.ListFineGrainedPersonalAccessTokenRequests(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListFineGrainedPersonalAccessTokenRequests returned error: %v", err)
	}
}

func TestOrganizationsService_ReviewPersonalAccessTokenRequest(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := ReviewPersonalAccessTokenRequestOptions{
		Action: "a",
		Reason: new("r"),
	}

	mux.HandleFunc("/orgs/o/personal-access-token-requests/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBody(t, r, input)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	res, err := client.Organizations.ReviewPersonalAccessTokenRequest(ctx, "o", 1, input)
	if err != nil {
		t.Errorf("Organizations.ReviewPersonalAccessTokenRequest returned error: %v", err)
	}

	if res.StatusCode != http.StatusNoContent {
		t.Errorf("Organizations.ReviewPersonalAccessTokenRequest returned %v, want %v", res.StatusCode, http.StatusNoContent)
	}

	const methodName = "ReviewPersonalAccessTokenRequest"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.ReviewPersonalAccessTokenRequest(ctx, "\n", 0, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.ReviewPersonalAccessTokenRequest(ctx, "o", 1, input)
	})
}

func TestOrganizationsService_ReviewPersonalAccessTokenRequestsInBulk(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := ReviewPersonalAccessTokenRequestsInBulkRequest{
		PatRequestIDs: []int64{42, 73},
		Action:        "deny",
		Reason:        new("Too broad"),
	}

	mux.HandleFunc("/orgs/o/personal-access-token-requests", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"pat_request_ids": [42, 73], "action": "deny", "reason": "Too broad"}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{}`)
	})

	ctx := t.Context()
	_, err := client.Organizations.ReviewPersonalAccessTokenRequestsInBulk(ctx, "o", input)
	if err != nil {
		t.Errorf("Organizations.ReviewPersonalAccessTokenRequestsInBulk returned error: %v", err)
	}

	const methodName = "ReviewPersonalAccessTokenRequestsInBulk"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.ReviewPersonalAccessTokenRequestsInBulk(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.ReviewPersonalAccessTokenRequestsInBulk(ctx, "o", input)
	})
}

func TestOrganizationsService_ListPersonalAccessTokenRequestRepositories(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-token-requests/42/repositories", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "35"})
		fmt.Fprint(w, `[{"id": 1296269, "name": "Hello-World", "private": true}]`)
	})

	ctx := t.Context()
	repos, _, err := client.Organizations.ListPersonalAccessTokenRequestRepositories(ctx, "o", 42, &ListOptions{Page: 2, PerPage: 35})
	if err != nil {
		t.Errorf("Organizations.ListPersonalAccessTokenRequestRepositories returned error: %v", err)
	}

	want := []*Repository{{ID: new(int64(1296269)), Name: new("Hello-World"), Private: new(true)}}
	if diff := cmp.Diff(want, repos); diff != "" {
		t.Errorf("Organizations.ListPersonalAccessTokenRequestRepositories mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListPersonalAccessTokenRequestRepositories"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListPersonalAccessTokenRequestRepositories(ctx, "\n", 42, nil)
		return err
	})
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListPersonalAccessTokenRequestRepositories(ctx, "\n", 42, &ListOptions{Page: 1})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListPersonalAccessTokenRequestRepositories(ctx, "o", 42, &ListOptions{Page: 2, PerPage: 35})
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_UpdatePersonalAccessTokens(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdatePersonalAccessTokensRequest{Action: "revoke", PatIDs: []int64{1296269, 1296280}}

	mux.HandleFunc("/orgs/o/personal-access-tokens", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"action": "revoke", "pat_ids": [1296269, 1296280]}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{}`)
	})

	ctx := t.Context()
	_, err := client.Organizations.UpdatePersonalAccessTokens(ctx, "o", input)
	if err != nil {
		t.Errorf("Organizations.UpdatePersonalAccessTokens returned error: %v", err)
	}

	const methodName = "UpdatePersonalAccessTokens"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.UpdatePersonalAccessTokens(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.UpdatePersonalAccessTokens(ctx, "o", input)
	})
}

func TestOrganizationsService_UpdatePersonalAccessToken(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdatePersonalAccessTokenRequest{Action: "revoke"}

	mux.HandleFunc("/orgs/o/personal-access-tokens/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"action": "revoke"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.UpdatePersonalAccessToken(ctx, "o", 42, input)
	if err != nil {
		t.Errorf("Organizations.UpdatePersonalAccessToken returned error: %v", err)
	}

	const methodName = "UpdatePersonalAccessToken"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.UpdatePersonalAccessToken(ctx, "\n", 42, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.UpdatePersonalAccessToken(ctx, "o", 42, input)
	})
}

func TestOrganizationsService_ListPersonalAccessTokenRepositories(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/personal-access-tokens/42/repositories", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "35"})
		fmt.Fprint(w, `[{"id": 1296269, "name": "Hello-World", "private": true}]`)
	})

	ctx := t.Context()
	repos, _, err := client.Organizations.ListPersonalAccessTokenRepositories(ctx, "o", 42, &ListOptions{Page: 2, PerPage: 35})
	if err != nil {
		t.Errorf("Organizations.ListPersonalAccessTokenRepositories returned error: %v", err)
	}

	want := []*Repository{{ID: new(int64(1296269)), Name: new("Hello-World"), Private: new(true)}}
	if diff := cmp.Diff(want, repos); diff != "" {
		t.Errorf("Organizations.ListPersonalAccessTokenRepositories mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListPersonalAccessTokenRepositories"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListPersonalAccessTokenRepositories(ctx, "\n", 42, nil)
		return err
	})
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListPersonalAccessTokenRepositories(ctx, "\n", 42, &ListOptions{Page: 1})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListPersonalAccessTokenRepositories(ctx, "o", 42, &ListOptions{Page: 2, PerPage: 35})
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
