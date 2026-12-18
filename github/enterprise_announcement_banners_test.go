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

func TestEnterpriseService_GetAnnouncementBanner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/announcement", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"announcement":"Maintenance tonight","expires_at":"2006-01-02T15:04:05Z","user_dismissible":true}`)
	})

	ctx := t.Context()
	got, _, err := client.Enterprise.GetAnnouncementBanner(ctx, "e")
	if err != nil {
		t.Fatalf("Enterprise.GetAnnouncementBanner returned error: %v", err)
	}

	want := &AnnouncementBanner{
		Announcement:    new("Maintenance tonight"),
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}
	if !cmp.Equal(got, want) {
		t.Errorf("Enterprise.GetAnnouncementBanner returned %+v, want %+v", got, want)
	}

	const methodName = "GetAnnouncementBanner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.GetAnnouncementBanner(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.GetAnnouncementBanner(ctx, "e")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_UpdateAnnouncementBanner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateAnnouncementBannerRequest{
		Announcement:    "Maintenance tonight",
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}

	mux.HandleFunc("/enterprises/e/announcement", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `{"announcement":"Maintenance tonight","expires_at":"2006-01-02T15:04:05Z","user_dismissible":true}`)
	})

	ctx := t.Context()
	got, _, err := client.Enterprise.UpdateAnnouncementBanner(ctx, "e", input)
	if err != nil {
		t.Fatalf("Enterprise.UpdateAnnouncementBanner returned error: %v", err)
	}

	want := &AnnouncementBanner{
		Announcement:    new("Maintenance tonight"),
		ExpiresAt:       &referenceTimestamp,
		UserDismissible: new(true),
	}
	if !cmp.Equal(got, want) {
		t.Errorf("Enterprise.UpdateAnnouncementBanner returned %+v, want %+v", got, want)
	}

	const methodName = "UpdateAnnouncementBanner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.UpdateAnnouncementBanner(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.UpdateAnnouncementBanner(ctx, "e", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_DeleteAnnouncementBanner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/announcement", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	resp, err := client.Enterprise.DeleteAnnouncementBanner(ctx, "e")
	if err != nil {
		t.Fatalf("Enterprise.DeleteAnnouncementBanner returned error: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Enterprise.DeleteAnnouncementBanner returned status %v, want %v", resp.StatusCode, http.StatusNoContent)
	}

	const methodName = "DeleteAnnouncementBanner"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Enterprise.DeleteAnnouncementBanner(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Enterprise.DeleteAnnouncementBanner(ctx, "e")
	})
}
