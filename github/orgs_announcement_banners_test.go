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

func TestOrganizationsService_GetAnnouncementBanner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/announcement", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"announcement":"Maintenance tonight","expires_at":"2006-01-02T15:04:05Z","user_dismissible":true}`)
	})

	ctx := t.Context()
	got, _, err := client.Organizations.GetAnnouncementBanner(ctx, "o")
	if err != nil {
		t.Fatalf("Organizations.GetAnnouncementBanner returned error: %v", err)
	}

	want := &AnnouncementBanner{
		Announcement:    new("Maintenance tonight"),
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}
	if !cmp.Equal(got, want) {
		t.Errorf("Organizations.GetAnnouncementBanner returned %+v, want %+v", got, want)
	}

	const methodName = "GetAnnouncementBanner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAnnouncementBanner(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAnnouncementBanner(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_GetAnnouncementBanner_invalidOrg(t *testing.T) {
	t.Parallel()
	client, _, _ := setup(t)

	ctx := t.Context()
	_, _, err := client.Organizations.GetAnnouncementBanner(ctx, "%")
	testURLParseError(t, err)
}

func TestOrganizationsService_UpdateAnnouncementBanner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateAnnouncementBannerRequest{
		Announcement:    "Maintenance tonight",
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}

	mux.HandleFunc("/orgs/o/announcement", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `{"announcement":"Maintenance tonight","expires_at":"2006-01-02T15:04:05Z","user_dismissible":true}`)
	})

	ctx := t.Context()
	got, _, err := client.Organizations.UpdateAnnouncementBanner(ctx, "o", input)
	if err != nil {
		t.Fatalf("Organizations.UpdateAnnouncementBanner returned error: %v", err)
	}

	want := &AnnouncementBanner{
		Announcement:    new("Maintenance tonight"),
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}
	if !cmp.Equal(got, want) {
		t.Errorf("Organizations.UpdateAnnouncementBanner returned %+v, want %+v", got, want)
	}

	const methodName = "UpdateAnnouncementBanner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.UpdateAnnouncementBanner(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.UpdateAnnouncementBanner(ctx, "o", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})

	t.Run("expires_at is not sent when unset", func(t *testing.T) {
		t.Parallel()
		client, mux, _ := setup(t)

		mux.HandleFunc("/orgs/o/announcement", func(w http.ResponseWriter, r *http.Request) {
			testMethod(t, r, "PATCH")
			testJSONBodyRaw(t, r, `{"announcement":"Maintenance tonight","user_dismissible":true}`)
			fmt.Fprint(w, `{"announcement":"Maintenance tonight","expires_at":null,"user_dismissible":true}`)
		})

		got, _, err := client.Organizations.UpdateAnnouncementBanner(t.Context(), "o", UpdateAnnouncementBannerRequest{Announcement: "Maintenance tonight", UserDismissible: new(true)})
		if err != nil {
			t.Fatalf("Organizations.UpdateAnnouncementBanner returned error: %v", err)
		}

		want := &AnnouncementBanner{Announcement: new("Maintenance tonight"), UserDismissible: new(true)}
		if !cmp.Equal(got, want) {
			t.Errorf("Organizations.UpdateAnnouncementBanner returned %+v, want %+v", got, want)
		}
	})
}

func TestOrganizationsService_UpdateAnnouncementBanner_invalidOrg(t *testing.T) {
	t.Parallel()
	client, _, _ := setup(t)

	ctx := t.Context()
	_, _, err := client.Organizations.UpdateAnnouncementBanner(ctx, "%", UpdateAnnouncementBannerRequest{Announcement: "a"})
	testURLParseError(t, err)
}

func TestOrganizationsService_DeleteAnnouncementBanner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/announcement", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	resp, err := client.Organizations.DeleteAnnouncementBanner(ctx, "o")
	if err != nil {
		t.Fatalf("Organizations.DeleteAnnouncementBanner returned error: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Organizations.DeleteAnnouncementBanner returned status %v, want %v", resp.StatusCode, http.StatusNoContent)
	}

	const methodName = "DeleteAnnouncementBanner"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.DeleteAnnouncementBanner(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.DeleteAnnouncementBanner(ctx, "o")
	})
}

func TestOrganizationsService_DeleteAnnouncementBanner_invalidOrg(t *testing.T) {
	t.Parallel()
	client, _, _ := setup(t)

	ctx := t.Context()
	_, err := client.Organizations.DeleteAnnouncementBanner(ctx, "%")
	testURLParseError(t, err)
}

func TestAnnouncementBanner_Marshal(t *testing.T) {
	t.Parallel()
	testJSONMarshal(t, &AnnouncementBanner{}, `{}`)

	u := &AnnouncementBanner{
		Announcement:    new("Maintenance tonight"),
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}

	want := `{
		"announcement": "Maintenance tonight",
		"expires_at": ` + referenceTimeStr + `,
		"user_dismissible": true
	}`

	testJSONMarshal(t, u, want)
}

func TestUpdateAnnouncementBannerRequest_Marshal(t *testing.T) {
	t.Parallel()
	testJSONMarshal(t, &UpdateAnnouncementBannerRequest{}, `{"announcement":""}`)

	u := &UpdateAnnouncementBannerRequest{
		Announcement:    "Maintenance tonight",
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}

	want := `{
		"announcement": "Maintenance tonight",
		"expires_at": ` + referenceTimeStr + `,
		"user_dismissible": true
	}`

	testJSONMarshal(t, u, want)
}
