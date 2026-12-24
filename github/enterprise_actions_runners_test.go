// Copyright 2020 The go-github AUTHORS. All rights reserved.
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

func TestEnterpriseService_CreateJITConfig(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreateJITConfigRequest{Name: "test", RunnerGroupID: 1, Labels: []string{"one", "two"}}

	mux.HandleFunc("/enterprises/o/actions/runners/generate-jitconfig", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `{"encoded_jit_config":"foo"}`)
	})

	ctx := t.Context()
	jitConfig, _, err := client.Enterprise.CreateJITConfig(ctx, "o", input)
	if err != nil {
		t.Errorf("Enterprise.CreateJITConfig returned error: %v", err)
	}

	want := &JITRunnerConfig{EncodedJITConfig: new("foo")}
	if !cmp.Equal(jitConfig, want) {
		t.Errorf("Enterprise.CreateJITConfig returned %+v, want %+v", jitConfig, want)
	}

	const methodName = "CreateJITConfig"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.CreateJITConfig(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.CreateJITConfig(ctx, "o", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_CreateRegistrationToken(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/actions/runners/registration-token", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		fmt.Fprint(w, `{"token":"LLBF3JGZDX3P5PMEXLND6TS6FCWO6","expires_at":`+referenceTimeStr+`}`)
	})

	ctx := t.Context()
	token, _, err := client.Enterprise.CreateRegistrationToken(ctx, "e")
	if err != nil {
		t.Errorf("Enterprise.CreateRegistrationToken returned error: %v", err)
	}

	want := &RegistrationToken{
		Token:     new("LLBF3JGZDX3P5PMEXLND6TS6FCWO6"),
		ExpiresAt: &referenceTimestamp,
	}
	if !cmp.Equal(token, want) {
		t.Errorf("Enterprise.CreateRegistrationToken returned %+v, want %+v", token, want)
	}

	const methodName = "CreateRegistrationToken"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.CreateRegistrationToken(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.CreateRegistrationToken(ctx, "e")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_ListRunners(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/actions/runners", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"name": "MBP", "per_page": "2", "page": "2"})
		fmt.Fprint(w, `{"total_count":1,"runners":[{"id":23,"name":"MBP","os":"macos","status":"online"}]}`)
	})

	opts := &ListRunnersOptions{
		Name:        new("MBP"),
		ListOptions: ListOptions{Page: 2, PerPage: 2},
	}
	ctx := t.Context()
	runners, _, err := client.Enterprise.ListRunners(ctx, "e", opts)
	if err != nil {
		t.Errorf("Enterprise.ListRunners returned error: %v", err)
	}

	want := &Runners{
		TotalCount: 1,
		Runners: []*Runner{
			{ID: new(int64(23)), Name: new("MBP"), OS: new("macos"), Status: new("online")},
		},
	}
	if !cmp.Equal(runners, want) {
		t.Errorf("Actions.ListRunners returned %+v, want %+v", runners, want)
	}

	const methodName = "ListRunners"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.ListRunners(ctx, "\n", &ListRunnersOptions{})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.ListRunners(ctx, "e", nil)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_GetRunner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/actions/runners/23", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"id":23,"name":"MBP","os":"macos","status":"online"}`)
	})

	ctx := t.Context()
	runner, _, err := client.Enterprise.GetRunner(ctx, "e", 23)
	if err != nil {
		t.Errorf("Enterprise.GetRunner returned error: %v", err)
	}

	want := &Runner{
		ID:     new(int64(23)),
		Name:   new("MBP"),
		OS:     new("macos"),
		Status: new("online"),
	}
	if !cmp.Equal(runner, want) {
		t.Errorf("Enterprise.GetRunner returned %+v, want %+v", runner, want)
	}

	const methodName = "GetRunner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.GetRunner(ctx, "\n", 23)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.GetRunner(ctx, "e", 23)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_RemoveRunner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/o/actions/runners/21", func(_ http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
	})

	ctx := t.Context()
	_, err := client.Enterprise.RemoveRunner(ctx, "o", 21)
	if err != nil {
		t.Errorf("Actions.RemoveRunner returned error: %v", err)
	}

	const methodName = "RemoveRunner"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Enterprise.RemoveRunner(ctx, "\n", 21)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Enterprise.RemoveRunner(ctx, "o", 21)
	})
}

func TestEnterpriseService_ListRunnerApplicationDownloads(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/o/actions/runners/downloads", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"os":"osx","architecture":"x64","download_url":"https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-osx-x64-2.164.0.tar.gz","filename":"actions-runner-osx-x64-2.164.0.tar.gz"},{"os":"linux","architecture":"x64","download_url":"https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-linux-x64-2.164.0.tar.gz","filename":"actions-runner-linux-x64-2.164.0.tar.gz"},{"os": "linux","architecture":"arm","download_url":"https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-linux-arm-2.164.0.tar.gz","filename":"actions-runner-linux-arm-2.164.0.tar.gz"},{"os":"win","architecture":"x64","download_url":"https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-win-x64-2.164.0.zip","filename":"actions-runner-win-x64-2.164.0.zip"},{"os":"linux","architecture":"arm64","download_url":"https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-linux-arm64-2.164.0.tar.gz","filename":"actions-runner-linux-arm64-2.164.0.tar.gz"}]`)
	})

	ctx := t.Context()
	downloads, _, err := client.Enterprise.ListRunnerApplicationDownloads(ctx, "o")
	if err != nil {
		t.Errorf("Enterprise.ListRunnerApplicationDownloads returned error: %v", err)
	}

	want := []*RunnerApplicationDownload{
		{OS: new("osx"), Architecture: new("x64"), DownloadURL: new("https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-osx-x64-2.164.0.tar.gz"), Filename: new("actions-runner-osx-x64-2.164.0.tar.gz")},
		{OS: new("linux"), Architecture: new("x64"), DownloadURL: new("https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-linux-x64-2.164.0.tar.gz"), Filename: new("actions-runner-linux-x64-2.164.0.tar.gz")},
		{OS: new("linux"), Architecture: new("arm"), DownloadURL: new("https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-linux-arm-2.164.0.tar.gz"), Filename: new("actions-runner-linux-arm-2.164.0.tar.gz")},
		{OS: new("win"), Architecture: new("x64"), DownloadURL: new("https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-win-x64-2.164.0.zip"), Filename: new("actions-runner-win-x64-2.164.0.zip")},
		{OS: new("linux"), Architecture: new("arm64"), DownloadURL: new("https://github.com/actions/runner/releases/download/v2.164.0/actions-runner-linux-arm64-2.164.0.tar.gz"), Filename: new("actions-runner-linux-arm64-2.164.0.tar.gz")},
	}
	if !cmp.Equal(downloads, want) {
		t.Errorf("Enterprise.ListRunnerApplicationDownloads returned %+v, want %+v", downloads, want)
	}

	const methodName = "ListRunnerApplicationDownloads"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.ListRunnerApplicationDownloads(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.ListRunnerApplicationDownloads(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_ListRunnerLabels(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/actions/runners/23/labels", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"total_count":2,"labels":[{"id":5,"name":"self-hosted","type":"read-only"},{"id":20,"name":"gpu","type":"custom"}]}`)
	})

	ctx := t.Context()
	labels, _, err := client.Enterprise.ListRunnerLabels(ctx, "e", 23)
	if err != nil {
		t.Errorf("Enterprise.ListRunnerLabels returned error: %v", err)
	}

	want := &RunnerLabelList{
		TotalCount: 2,
		Labels: []*RunnerLabels{
			{ID: new(int64(5)), Name: new("self-hosted"), Type: new("read-only")},
			{ID: new(int64(20)), Name: new("gpu"), Type: new("custom")},
		},
	}
	if !cmp.Equal(labels, want) {
		t.Errorf("Enterprise.ListRunnerLabels returned %+v, want %+v", labels, want)
	}

	const methodName = "ListRunnerLabels"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.ListRunnerLabels(ctx, "\n", -1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.ListRunnerLabels(ctx, "e", 23)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_AddRunnerLabels(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RunnerLabelsRequest{Labels: []string{"gpu"}}

	mux.HandleFunc("/enterprises/e/actions/runners/23/labels", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `{"total_count":2,"labels":[{"id":5,"name":"self-hosted","type":"read-only"},{"id":20,"name":"gpu","type":"custom"}]}`)
	})

	ctx := t.Context()
	labels, _, err := client.Enterprise.AddRunnerLabels(ctx, "e", 23, input)
	if err != nil {
		t.Errorf("Enterprise.AddRunnerLabels returned error: %v", err)
	}

	want := &RunnerLabelList{
		TotalCount: 2,
		Labels: []*RunnerLabels{
			{ID: new(int64(5)), Name: new("self-hosted"), Type: new("read-only")},
			{ID: new(int64(20)), Name: new("gpu"), Type: new("custom")},
		},
	}
	if !cmp.Equal(labels, want) {
		t.Errorf("Enterprise.AddRunnerLabels returned %+v, want %+v", labels, want)
	}

	const methodName = "AddRunnerLabels"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.AddRunnerLabels(ctx, "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.AddRunnerLabels(ctx, "e", 23, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_SetRunnerLabels(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := RunnerLabelsRequest{Labels: []string{"gpu"}}

	mux.HandleFunc("/enterprises/e/actions/runners/23/labels", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBody(t, r, input)
		fmt.Fprint(w, `{"total_count":2,"labels":[{"id":5,"name":"self-hosted","type":"read-only"},{"id":20,"name":"gpu","type":"custom"}]}`)
	})

	ctx := t.Context()
	labels, _, err := client.Enterprise.SetRunnerLabels(ctx, "e", 23, input)
	if err != nil {
		t.Errorf("Enterprise.SetRunnerLabels returned error: %v", err)
	}

	want := &RunnerLabelList{
		TotalCount: 2,
		Labels: []*RunnerLabels{
			{ID: new(int64(5)), Name: new("self-hosted"), Type: new("read-only")},
			{ID: new(int64(20)), Name: new("gpu"), Type: new("custom")},
		},
	}
	if !cmp.Equal(labels, want) {
		t.Errorf("Enterprise.SetRunnerLabels returned %+v, want %+v", labels, want)
	}

	const methodName = "SetRunnerLabels"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.SetRunnerLabels(ctx, "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.SetRunnerLabels(ctx, "e", 23, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_RemoveAllRunnerLabels(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/actions/runners/23/labels", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		fmt.Fprint(w, `{"total_count":1,"labels":[{"id":5,"name":"self-hosted","type":"read-only"}]}`)
	})

	ctx := t.Context()
	labels, _, err := client.Enterprise.RemoveAllRunnerLabels(ctx, "e", 23)
	if err != nil {
		t.Errorf("Enterprise.RemoveAllRunnerLabels returned error: %v", err)
	}

	want := &RunnerLabelList{
		TotalCount: 1,
		Labels: []*RunnerLabels{
			{ID: new(int64(5)), Name: new("self-hosted"), Type: new("read-only")},
		},
	}
	if !cmp.Equal(labels, want) {
		t.Errorf("Enterprise.RemoveAllRunnerLabels returned %+v, want %+v", labels, want)
	}

	const methodName = "RemoveAllRunnerLabels"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.RemoveAllRunnerLabels(ctx, "\n", -1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.RemoveAllRunnerLabels(ctx, "e", 23)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestEnterpriseService_RemoveRunnerLabel(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/actions/runners/23/labels/{name}", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		if got, want := r.PathValue("name"), "a/b c"; got != want {
			t.Errorf("label name = %q, want %q", got, want)
		}
		fmt.Fprint(w, `{"total_count":2,"labels":[{"id":5,"name":"self-hosted","type":"read-only"},{"id":20,"name":"gpu","type":"custom"}]}`)
	})

	ctx := t.Context()
	labels, _, err := client.Enterprise.RemoveRunnerLabel(ctx, "e", 23, "a/b c")
	if err != nil {
		t.Errorf("Enterprise.RemoveRunnerLabel returned error: %v", err)
	}

	want := &RunnerLabelList{
		TotalCount: 2,
		Labels: []*RunnerLabels{
			{ID: new(int64(5)), Name: new("self-hosted"), Type: new("read-only")},
			{ID: new(int64(20)), Name: new("gpu"), Type: new("custom")},
		},
	}
	if !cmp.Equal(labels, want) {
		t.Errorf("Enterprise.RemoveRunnerLabel returned %+v, want %+v", labels, want)
	}

	const methodName = "RemoveRunnerLabel"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Enterprise.RemoveRunnerLabel(ctx, "\n", -1, "a/b c")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Enterprise.RemoveRunnerLabel(ctx, "e", 23, "a/b c")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
