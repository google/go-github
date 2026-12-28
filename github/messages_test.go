// Copyright 2016 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestMessageMAC_BadHashTypePrefix(t *testing.T) {
	t.Parallel()
	const signature = "bogus1=1234567"
	if _, _, err := messageMAC(signature); err == nil {
		t.Fatal("messageMAC returned nil; wanted error")
	}
}

func TestValidatePayload(t *testing.T) {
	t.Parallel()
	const defaultBody = `{"yo":true}` // All tests below use the default request body and signature.
	const defaultSignature = "sha1=126f2c800419c60137ce748d7672e77b65cf16d6"
	secretKey := []byte("0123456789abcdef")
	tests := []struct {
		secretKey       []byte
		signature       string
		signatureHeader string
		wantPayload     string
	}{
		// The following tests generate expected errors:
		{secretKey: secretKey},                           // Missing signature
		{secretKey: secretKey, signature: "yo"},          // Missing signature prefix
		{secretKey: secretKey, signature: "sha1=yo"},     // Signature not hex string
		{secretKey: secretKey, signature: "sha1=012345"}, // Invalid signature
		{signature: defaultSignature},                    // signature without secretKey

		// The following tests expect err=nil:
		{
			// no secretKey and no signature still passes validation
			wantPayload: defaultBody,
		},
		{
			secretKey:   secretKey,
			signature:   defaultSignature,
			wantPayload: defaultBody,
		},
		{
			secretKey:   secretKey,
			signature:   "sha256=b1f8020f5b4cd42042f807dd939015c4a418bc1ff7f604dd55b0a19b5d953d9b",
			wantPayload: defaultBody,
		},
		{
			secretKey:       secretKey,
			signature:       "sha256=b1f8020f5b4cd42042f807dd939015c4a418bc1ff7f604dd55b0a19b5d953d9b",
			signatureHeader: SHA256SignatureHeader,
			wantPayload:     defaultBody,
		},
		{
			secretKey:   secretKey,
			signature:   "sha512=8456767023c1195682e182a23b3f5d19150ecea598fde8cb85918f7281b16079471b1329f92b912c4d8bd7455cb159777db8f29608b20c7c87323ba65ae62e1f",
			wantPayload: defaultBody,
		},
	}

	for i, test := range tests {
		t.Run(fmt.Sprintf("case_%v", i), func(t *testing.T) {
			t.Parallel()
			buf := bytes.NewBufferString(defaultBody)
			req, err := http.NewRequest("GET", "http://localhost/event", buf)
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}
			if test.signature != "" {
				if test.signatureHeader != "" {
					req.Header.Set(test.signatureHeader, test.signature)
				} else {
					req.Header.Set(SHA1SignatureHeader, test.signature)
				}
			}
			req.Header.Set("Content-Type", "application/json")

			got, err := ValidatePayload(req, test.secretKey)
			if err != nil {
				if test.wantPayload != "" {
					t.Errorf("ValidatePayload(%#v): err = %v, want nil", test, err)
				}
				return
			}
			if string(got) != test.wantPayload {
				t.Errorf("ValidatePayload = %q, want %q", got, test.wantPayload)
			}
		})
	}
}

func TestValidatePayload_FormGet(t *testing.T) {
	t.Parallel()
	payload := `{"yo":true}`
	signature := "sha1=3374ef144403e8035423b23b02e2c9d7a4c50368"
	secretKey := []byte("0123456789abcdef")

	form := url.Values{}
	form.Add("payload", payload)
	req, err := http.NewRequest("POST", "http://localhost/event", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.PostForm = form
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set(SHA1SignatureHeader, signature)

	got, err := ValidatePayload(req, secretKey)
	if err != nil {
		t.Errorf("ValidatePayload(%#v): err = %v, want nil", payload, err)
	}
	if string(got) != payload {
		t.Errorf("ValidatePayload = %q, want %q", got, payload)
	}

	// check that if payload is invalid we get error
	req.Header.Set(SHA1SignatureHeader, "invalid signature")
	if _, err = ValidatePayload(req, []byte{0}); err == nil {
		t.Error("ValidatePayload = nil, want err")
	}
}

func TestValidatePayload_FormPost(t *testing.T) {
	t.Parallel()
	payload := `{"yo":true}`
	signature := "sha1=3374ef144403e8035423b23b02e2c9d7a4c50368"
	secretKey := []byte("0123456789abcdef")

	form := url.Values{}
	form.Set("payload", payload)
	buf := bytes.NewBufferString(form.Encode())
	req, err := http.NewRequest("POST", "http://localhost/event", buf)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set(SHA1SignatureHeader, signature)

	got, err := ValidatePayload(req, secretKey)
	if err != nil {
		t.Errorf("ValidatePayload(%#v): err = %v, want nil", payload, err)
	}
	if string(got) != payload {
		t.Errorf("ValidatePayload = %q, want %q", got, payload)
	}

	// check that if payload is invalid we get error
	req.Header.Set(SHA1SignatureHeader, "invalid signature")
	if _, err = ValidatePayload(req, []byte{0}); err == nil {
		t.Error("ValidatePayload = nil, want err")
	}
}

func TestValidatePayload_InvalidContentType(t *testing.T) {
	t.Parallel()
	req, err := http.NewRequest("POST", "http://localhost/event", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "invalid content type")
	if _, err = ValidatePayload(req, nil); err == nil {
		t.Error("ValidatePayload = nil, want err")
	}
}

func TestValidatePayload_NoSecretKey(t *testing.T) {
	t.Parallel()
	payload := `{"yo":true}`

	form := url.Values{}
	form.Set("payload", payload)
	buf := bytes.NewBufferString(form.Encode())
	req, err := http.NewRequest("POST", "http://localhost/event", buf)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	got, err := ValidatePayload(req, nil)
	if err != nil {
		t.Errorf("ValidatePayload(%#v): err = %v, want nil", payload, err)
	}
	if string(got) != payload {
		t.Errorf("ValidatePayload = %q, want %q", got, payload)
	}
}

// badReader satisfies io.Reader but always returns an error.
type badReader struct{}

func (b *badReader) Read([]byte) (int, error) {
	return 0, errors.New("bad reader")
}

func (b *badReader) Close() error { return errors.New("bad reader") }

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

func TestValidatePayload_BadRequestBody(t *testing.T) {
	t.Parallel()
	tests := []struct {
		contentType string
	}{
		{contentType: "application/json"},
		{contentType: "application/x-www-form-urlencoded"},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test #%v", i), func(t *testing.T) {
			t.Parallel()
			req := &http.Request{
				Header: http.Header{"Content-Type": []string{tt.contentType}},
				Body:   &badReader{},
			}
			if _, err := ValidatePayload(req, nil); err == nil {
				t.Fatal("ValidatePayload returned nil; want error")
			}
		})
	}
}

func TestValidatePayload_OversizedBody(t *testing.T) {
	t.Parallel()
	tests := []struct {
		contentType string
	}{
		{contentType: "application/json"},
		{contentType: "application/x-www-form-urlencoded"},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test #%v", i), func(t *testing.T) {
			t.Parallel()
			// Simulate a reader that reports more than maxPayloadSize bytes.
			oversized := io.LimitReader(readerFunc(func(p []byte) (int, error) {
				for i := range p {
					p[i] = 0
				}
				return len(p), nil
			}), maxPayloadSize+1)
			req := &http.Request{
				Header: http.Header{"Content-Type": []string{tt.contentType}},
				Body:   io.NopCloser(oversized),
			}
			_, err := ValidatePayload(req, nil)
			if err == nil {
				t.Fatal("ValidatePayload returned nil; want error for oversized body")
			}
			if want := "webhook payload exceeds maximum allowed size"; err.Error() != want {
				t.Errorf("ValidatePayload error = %q, want %q", err.Error(), want)
			}
		})
	}
}

func TestValidatePayload_InvalidContentTypeParams(t *testing.T) {
	t.Parallel()
	req, err := http.NewRequest("POST", "http://localhost/event", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=")
	if _, err = ValidatePayload(req, nil); err == nil {
		t.Error("ValidatePayload = nil, want err")
	}
}

func TestValidatePayload_ValidContentTypeParams(t *testing.T) {
	t.Parallel()
	requestBody := `{"yo":true}`
	buf := bytes.NewBufferString(requestBody)

	req, err := http.NewRequest("POST", "http://localhost/event", buf)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	_, err = ValidatePayload(req, nil)
	if err != nil {
		t.Error("ValidatePayload = nil, want err")
	}
}

func TestParseWebHook(t *testing.T) {
	t.Parallel()
	tests := []struct {
		payload     any
		messageType string
	}{
		{
			payload:     &BranchProtectionConfigurationEvent{},
			messageType: "branch_protection_configuration",
		},
		{
			payload:     &BranchProtectionRuleEvent{},
			messageType: "branch_protection_rule",
		},
		{
			payload:     &CheckRunEvent{},
			messageType: "check_run",
		},
		{
			payload:     &CheckSuiteEvent{},
			messageType: "check_suite",
		},
		{
			payload:     &CodeScanningAlertEvent{},
			messageType: "code_scanning_alert",
		},
		{
			payload:     &CommitCommentEvent{},
			messageType: "commit_comment",
		},
		{
			payload:     &ContentReferenceEvent{},
			messageType: "content_reference",
		},
		{
			payload:     &CreateEvent{},
			messageType: "create",
		},
		{
			payload:     &CustomPropertyEvent{},
			messageType: "custom_property",
		},
		{
			payload:     &CustomPropertyValuesEvent{},
			messageType: "custom_property_values",
		},
		{
			payload:     &DeleteEvent{},
			messageType: "delete",
		},
		{
			payload:     &DependabotAlertEvent{},
			messageType: "dependabot_alert",
		},
		{
			payload:     &DeployKeyEvent{},
			messageType: "deploy_key",
		},
		{
			payload:     &DeploymentEvent{},
			messageType: "deployment",
		},
		{
			payload:     &DeploymentProtectionRuleEvent{},
			messageType: "deployment_protection_rule",
		},
		{
			payload:     &DeploymentReviewEvent{},
			messageType: "deployment_review",
		},
		{
			payload:     &DeploymentStatusEvent{},
			messageType: "deployment_status",
		},
		{
			payload:     &DiscussionCommentEvent{},
			messageType: "discussion_comment",
		},
		{
			payload:     &DiscussionEvent{},
			messageType: "discussion",
		},
		{
			payload:     &ForkEvent{},
			messageType: "fork",
		},
		{
			payload:     &GitHubAppAuthorizationEvent{},
			messageType: "github_app_authorization",
		},
		{
			payload:     &GollumEvent{},
			messageType: "gollum",
		},
		{
			payload:     &InstallationEvent{},
			messageType: "installation",
		},
		{
			payload:     &InstallationRepositoriesEvent{},
			messageType: "installation_repositories",
		},
		{
			payload:     &InstallationTargetEvent{},
			messageType: "installation_target",
		},
		{
			payload:     &IssueCommentEvent{},
			messageType: "issue_comment",
		},
		{
			payload:     &IssueDependenciesEvent{},
			messageType: "issue_dependencies",
		},
		{
			payload:     &IssuesEvent{},
			messageType: "issues",
		},
		{
			payload:     &LabelEvent{},
			messageType: "label",
		},
		{
			payload:     &MarketplacePurchaseEvent{},
			messageType: "marketplace_purchase",
		},
		{
			payload:     &MemberEvent{},
			messageType: "member",
		},
		{
			payload:     &MembershipEvent{},
			messageType: "membership",
		},
		{
			payload:     &MergeGroupEvent{},
			messageType: "merge_group",
		},
		{
			payload:     &MetaEvent{},
			messageType: "meta",
		},
		{
			payload:     &MilestoneEvent{},
			messageType: "milestone",
		},
		{
			payload:     &OrganizationEvent{},
			messageType: "organization",
		},
		{
			payload:     &OrganizationCustomPropertyEvent{},
			messageType: "organization_custom_property",
		},
		{
			payload:     &OrganizationCustomPropertyValuesEvent{},
			messageType: "organization_custom_property_values",
		},
		{
			payload:     &OrgBlockEvent{},
			messageType: "org_block",
		},
		{
			payload:     &PackageEvent{},
			messageType: "package",
		},
		{
			payload:     &PageBuildEvent{},
			messageType: "page_build",
		},
		{
			payload:     &PersonalAccessTokenRequestEvent{},
			messageType: "personal_access_token_request",
		},
		{
			payload:     &PingEvent{},
			messageType: "ping",
		},
		{
			payload:     &ProjectV2Event{},
			messageType: "projects_v2",
		},
		{
			payload:     &ProjectV2ItemEvent{},
			messageType: "projects_v2_item",
		},
		{
			payload:     &ProjectV2StatusUpdateEvent{},
			messageType: "projects_v2_status_update",
		},
		{
			payload:     &PublicEvent{},
			messageType: "public",
		},
		{
			payload:     &PullRequestEvent{},
			messageType: "pull_request",
		},
		{
			payload:     &PullRequestReviewEvent{},
			messageType: "pull_request_review",
		},
		{
			payload:     &PullRequestReviewCommentEvent{},
			messageType: "pull_request_review_comment",
		},
		{
			payload:     &PullRequestReviewThreadEvent{},
			messageType: "pull_request_review_thread",
		},
		{
			payload:     &PullRequestTargetEvent{},
			messageType: "pull_request_target",
		},
		{
			payload:     &PushEvent{},
			messageType: "push",
		},
		{
			payload:     &RegistryPackageEvent{},
			messageType: "registry_package",
		},
		{
			payload:     &ReleaseEvent{},
			messageType: "release",
		},
		{
			payload:     &RepositoryAdvisoryEvent{},
			messageType: "repository_advisory",
		},
		{
			payload:     &RepositoryEvent{},
			messageType: "repository",
		},
		{
			payload:     &RepositoryRulesetEvent{},
			messageType: "repository_ruleset",
		},
		{
			payload:     &RepositoryVulnerabilityAlertEvent{},
			messageType: "repository_vulnerability_alert",
		},
		{
			payload:     &SecretScanningAlertEvent{},
			messageType: "secret_scanning_alert",
		},
		{
			payload:     &SecretScanningAlertLocationEvent{},
			messageType: "secret_scanning_alert_location",
		},
		{
			payload:     &SecretScanningScanEvent{},
			messageType: "secret_scanning_scan",
		},
		{
			payload:     &SecurityAdvisoryEvent{},
			messageType: "security_advisory",
		},
		{
			payload:     &SecurityAndAnalysisEvent{},
			messageType: "security_and_analysis",
		},
		{
			payload:     &SponsorshipEvent{},
			messageType: "sponsorship",
		},
		{
			payload:     &StarEvent{},
			messageType: "star",
		},
		{
			payload:     &StatusEvent{},
			messageType: "status",
		},
		{
			payload:     &SubIssuesEvent{},
			messageType: "sub_issues",
		},
		{
			payload:     &TeamEvent{},
			messageType: "team",
		},
		{
			payload:     &TeamAddEvent{},
			messageType: "team_add",
		},
		{
			payload:     &UserEvent{},
			messageType: "user",
		},
		{
			payload:     &WatchEvent{},
			messageType: "watch",
		},
		{
			payload:     &RepositoryImportEvent{},
			messageType: "repository_import",
		},
		{
			payload:     &RepositoryDispatchEvent{},
			messageType: "repository_dispatch",
		},
		{
			payload:     &WorkflowDispatchEvent{},
			messageType: "workflow_dispatch",
		},
		{
			payload:     &WorkflowJobEvent{},
			messageType: "workflow_job",
		},
		{
			payload:     &WorkflowRunEvent{},
			messageType: "workflow_run",
		},
	}

	for _, test := range tests {
		t.Run(test.messageType, func(t *testing.T) {
			t.Parallel()
			p, err := json.Marshal(test.payload)
			if err != nil {
				t.Fatalf("Marshal(%#v): %v", test.payload, err)
			}
			got, err := ParseWebHook(test.messageType, p)
			if err != nil {
				t.Fatalf("ParseWebHook: %v", err)
			}
			if want := test.payload; !cmp.Equal(got, want) {
				t.Errorf("ParseWebHook(%#v, %#v) = %#v, want %#v", test.messageType, p, got, want)
			}
		})
	}
}

func TestAllMessageTypesMapped(t *testing.T) {
	t.Parallel()
	for _, mt := range MessageTypes() {
		if obj := EventForType(mt); obj == nil {
			t.Errorf("messageMap missing message type %q", mt)
		}
	}
}

func TestParseWebHook_enterprise(t *testing.T) {
	t.Parallel()
	// GitHub doesn't document an enterprise for these.
	without := []string{
		"content_reference",
		"deployment_protection_rule",
		"github_app_authorization",
		"issue_dependencies",
		"merge_group",
		"ping",
		"projects_v2",
		"projects_v2_item",
		"projects_v2_status_update",
		"pull_request_target",
		"secret_scanning_alert_location",
		"sub_issues",
	}
	for _, mt := range MessageTypes() {
		if slices.Contains(without, mt) {
			continue
		}
		event, err := ParseWebHook(mt, []byte(`{"enterprise":{"slug":"e"}}`))
		if err != nil {
			t.Errorf("ParseWebHook(%q): %v", mt, err)
			continue
		}
		e, ok := event.(interface{ GetEnterprise() *Enterprise })
		if !ok {
			t.Errorf("%T has no Enterprise field", event)
			continue
		}
		if got, want := e.GetEnterprise().GetSlug(), "e"; got != want {
			t.Errorf("%T.Enterprise.Slug = %q, want %q", event, got, want)
		}
	}
}

func TestUnknownMessageType(t *testing.T) {
	t.Parallel()
	if obj := EventForType("unknown"); obj != nil {
		t.Errorf("EventForType(unknown) = %#v, want nil", obj)
	}
	if obj := EventForType(""); obj != nil {
		t.Errorf(`EventForType("") = %#v, want nil`, obj)
	}
}

func TestParseWebHook_BadMessageType(t *testing.T) {
	t.Parallel()
	if _, err := ParseWebHook("bogus message type", []byte("{}")); err == nil {
		t.Fatal("ParseWebHook returned nil; wanted error")
	}
}

func TestValidatePayloadFromBody_UnableToParseBody(t *testing.T) {
	t.Parallel()
	if _, err := ValidatePayloadFromBody("application/x-www-form-urlencoded", bytes.NewReader([]byte(`%`)), "sha1=", []byte{}); err == nil {
		t.Error("ValidatePayloadFromBody returned nil; wanted error")
	}
}

func TestValidatePayloadFromBody_UnsupportedContentType(t *testing.T) {
	t.Parallel()
	if _, err := ValidatePayloadFromBody("invalid", bytes.NewReader([]byte(`{}`)), "sha1=", []byte{}); err == nil {
		t.Error("ValidatePayloadFromBody returned nil; wanted error")
	}
}

func TestDeliveryID(t *testing.T) {
	t.Parallel()
	id := "8970a780-244e-11e7-91ca-da3aabcb9793"
	req, err := http.NewRequest("POST", "http://localhost", nil)
	if err != nil {
		t.Fatalf("DeliveryID: %v", err)
	}
	req.Header.Set("X-Github-Delivery", id)

	got := DeliveryID(req)
	if got != id {
		t.Errorf("DeliveryID(%#v) = %q, want %q", req, got, id)
	}
}

func TestWebHookType(t *testing.T) {
	t.Parallel()
	want := "yo"
	req := &http.Request{
		Header: http.Header{EventTypeHeader: []string{want}},
	}
	if got := WebHookType(req); got != want {
		t.Errorf("WebHookType = %q, want %q", got, want)
	}
}

func TestParseWebHook_ReleaseEvent_Edited(t *testing.T) {
	t.Parallel()
	rawJSON := []byte(`{
		"action": "edited",
		"changes": {
			"body": {
				"from": "Old body"
			},
			"name": {
				"from": "Old name"
			},
			"tag_name": {
				"from": "v1.0.0-rc1"
			},
			"make_latest": {
				"to": true
			}
		},
		"release": {
			"id": 12345,
			"tag_name": "v1.0.0",
			"name": "Release 1.0.0",
			"body": "New body"
		},
		"enterprise": {
			"id": 1,
			"slug": "octocat-enterprise"
		}
	}`)

	got, err := ParseWebHook("release", rawJSON)
	if err != nil {
		t.Fatalf("ParseWebHook failed: %v", err)
	}

	event, ok := got.(*ReleaseEvent)
	if !ok {
		t.Fatalf("ParseWebHook returned %v, want *ReleaseEvent", got)
	}

	want := &ReleaseEvent{
		Action: new("edited"),
		Changes: &ReleaseChanges{
			Body:       &ReleaseChangeFrom{From: "Old body"},
			Name:       &ReleaseChangeFrom{From: "Old name"},
			TagName:    &ReleaseChangeFrom{From: "v1.0.0-rc1"},
			MakeLatest: &ReleaseChangeToBool{To: true},
		},
		Release: &RepositoryRelease{
			ID:      12345,
			TagName: "v1.0.0",
			Name:    new("Release 1.0.0"),
			Body:    new("New body"),
		},
		Enterprise: &Enterprise{
			ID:   new(1),
			Slug: new("octocat-enterprise"),
		},
	}

	if !cmp.Equal(event, want) {
		t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(event, want))
	}
}

func TestParseWebHook_DiscussionAnswerChosenBy(t *testing.T) {
	t.Parallel()
	answered := &Discussion{
		Number:         new(1),
		AnswerChosenBy: &User{Login: new("octocat"), ID: new(int64(1))},
	}
	unanswered := &Discussion{Number: new(1)}

	tests := []struct {
		name        string
		messageType string
		payload     string
		want        any
	}{
		{
			name:        "discussion with answer",
			messageType: "discussion",
			payload:     `{"action":"answered","discussion":{"number":1,"answer_chosen_by":{"login":"octocat","id":1}}}`,
			want:        &DiscussionEvent{Action: new("answered"), Discussion: answered},
		},
		{
			name:        "discussion without answer",
			messageType: "discussion",
			payload:     `{"action":"edited","discussion":{"number":1,"answer_chosen_by":null}}`,
			want:        &DiscussionEvent{Action: new("edited"), Discussion: unanswered},
		},
		{
			name:        "discussion comment with answer",
			messageType: "discussion_comment",
			payload:     `{"action":"created","discussion":{"number":1,"answer_chosen_by":{"login":"octocat","id":1}}}`,
			want:        &DiscussionCommentEvent{Action: new("created"), Discussion: answered},
		},
		{
			name:        "discussion comment without answer",
			messageType: "discussion_comment",
			payload:     `{"action":"created","discussion":{"number":1,"answer_chosen_by":null}}`,
			want:        &DiscussionCommentEvent{Action: new("created"), Discussion: unanswered},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_DiscussionActions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		messageType string
		payload     string
		want        any
	}{
		{
			name:        "answered",
			messageType: "discussion",
			payload:     `{"action":"answered","answer":{"id":1,"body":"Use v2"}}`,
			want: &DiscussionEvent{
				Action: new("answered"),
				Answer: &CommentDiscussion{ID: new(int64(1)), Body: new("Use v2")},
			},
		},
		{
			name:        "unanswered",
			messageType: "discussion",
			payload:     `{"action":"unanswered","old_answer":{"id":1,"body":"Use v2"}}`,
			want: &DiscussionEvent{
				Action:    new("unanswered"),
				OldAnswer: &CommentDiscussion{ID: new(int64(1)), Body: new("Use v2")},
			},
		},
		{
			name:        "labeled",
			messageType: "discussion",
			payload:     `{"action":"labeled","label":{"id":2,"name":"bug"}}`,
			want: &DiscussionEvent{
				Action: new("labeled"),
				Label:  &Label{ID: 2, Name: "bug"},
			},
		},
		{
			name:        "edited",
			messageType: "discussion",
			payload:     `{"action":"edited","changes":{"title":{"from":"Old title"},"body":{"from":"Old body"}}}`,
			want: &DiscussionEvent{
				Action: new("edited"),
				Changes: &DiscussionChange{
					Title: &EditTitle{From: new("Old title")},
					Body:  &EditBody{From: new("Old body")},
				},
			},
		},
		{
			name:        "category_changed",
			messageType: "discussion",
			payload:     `{"action":"category_changed","changes":{"category":{"from":{"id":3,"slug":"q-a"}}}}`,
			want: &DiscussionEvent{
				Action: new("category_changed"),
				Changes: &DiscussionChange{
					Category: &DiscussionCategoryChange{
						From: &DiscussionCategory{ID: new(int64(3)), Slug: new("q-a")},
					},
				},
			},
		},
		{
			name:        "transferred",
			messageType: "discussion",
			payload:     `{"action":"transferred","changes":{"new_discussion":{"number":4},"new_repository":{"full_name":"o/r"}}}`,
			want: &DiscussionEvent{
				Action: new("transferred"),
				Changes: &DiscussionChange{
					NewDiscussion: &Discussion{Number: new(4)},
					NewRepository: &Repository{FullName: new("o/r")},
				},
			},
		},
		{
			name:        "comment edited",
			messageType: "discussion_comment",
			payload:     `{"action":"edited","changes":{"body":{"from":"Old body"}}}`,
			want: &DiscussionCommentEvent{
				Action:  new("edited"),
				Changes: &EditChange{Body: &EditBody{From: new("Old body")}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_MemberEditedOldPermission(t *testing.T) {
	t.Parallel()
	payload := `{"action":"edited","changes":{"old_permission":{"from":"write"}}}`

	got, err := ParseWebHook("member", []byte(payload))
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}
	want := &MemberEvent{
		Action: new("edited"),
		Changes: &MemberChanges{
			OldPermission: &MemberChangesOldPermission{From: "write"},
		},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, want))
	}
}

func TestParseWebHook_RepositoryAdvisoryEvent(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"action": "reported",
		"repository_advisory": {
			"ghsa_id": "GHSA-xxxx-xxxx-xxxx",
			"severity": "high",
			"state": "triage",
			"submission": {"accepted": false}
		},
		"enterprise": {"slug": "e"},
		"organization": {"login": "o"},
		"repository": {"full_name": "o/r"},
		"sender": {"login": "octocat"},
		"installation": {"id": 1}
	}`)

	got, err := ParseWebHook("repository_advisory", payload)
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &RepositoryAdvisoryEvent{
		Action: new("reported"),
		RepositoryAdvisory: &SecurityAdvisory{
			GHSAID:     new("GHSA-xxxx-xxxx-xxxx"),
			Severity:   new("high"),
			State:      new("triage"),
			Submission: &SecurityAdvisorySubmission{Accepted: new(false)},
		},
		Enterprise:   &Enterprise{Slug: new("e")},
		Organization: &Organization{Login: new("o")},
		Repo:         &Repository{FullName: new("o/r")},
		Sender:       &User{Login: new("octocat")},
		Installation: &Installation{ID: new(int64(1))},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_SecretScanningScanEvent(t *testing.T) {
	t.Parallel()
	startedAt := &Timestamp{time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	completedAt := &Timestamp{time.Date(2026, time.January, 2, 3, 5, 5, 0, time.UTC)}
	tests := []struct {
		name    string
		payload string
		want    *SecretScanningScanEvent
	}{
		{
			name: "pattern version",
			payload: `{
				"action": "completed",
				"type": "pattern-version-backfill",
				"source": "git",
				"started_at": "2026-01-02T03:04:05Z",
				"completed_at": "2026-01-02T03:05:05Z",
				"secret_types": ["adafruit_io_key"],
				"custom_pattern_name": null,
				"custom_pattern_scope": null,
				"repository": {"full_name": "o/r"}
			}`,
			want: &SecretScanningScanEvent{
				Action:      new("completed"),
				Type:        new("pattern-version-backfill"),
				Source:      new("git"),
				StartedAt:   startedAt,
				CompletedAt: completedAt,
				SecretTypes: []string{"adafruit_io_key"},
				Repo:        &Repository{FullName: new("o/r")},
			},
		},
		{
			name: "custom pattern",
			payload: `{
				"action": "completed",
				"type": "custom-pattern-backfill",
				"source": "issues",
				"started_at": "2026-01-02T03:04:05Z",
				"completed_at": "2026-01-02T03:05:05Z",
				"custom_pattern_name": "My token",
				"custom_pattern_scope": "organization",
				"enterprise": {"slug": "e"},
				"organization": {"login": "o"},
				"sender": {"login": "octocat"},
				"installation": {"id": 1}
			}`,
			want: &SecretScanningScanEvent{
				Action:             new("completed"),
				Type:               new("custom-pattern-backfill"),
				Source:             new("issues"),
				StartedAt:          startedAt,
				CompletedAt:        completedAt,
				CustomPatternName:  new("My token"),
				CustomPatternScope: new("organization"),
				Enterprise:         &Enterprise{Slug: new("e")},
				Organization:       &Organization{Login: new("o")},
				Sender:             &User{Login: new("octocat")},
				Installation:       &Installation{ID: new(int64(1))},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook("secret_scanning_scan", []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
			}
		})
	}
}

func TestParseWebHook_BranchProtectionRuleLock(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"action": "edited",
		"rule": {
			"id": 1,
			"create_protected": false,
			"lock_branch_enforcement_level": "off",
			"lock_allows_fork_sync": false
		},
		"changes": {
			"lock_branch_enforcement_level": {"from": "everyone"},
			"lock_allows_fork_sync": {"from": true}
		}
	}`)

	got, err := ParseWebHook("branch_protection_rule", payload)
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &BranchProtectionRuleEvent{
		Action: new("edited"),
		Rule: &BranchProtectionRule{
			ID:                         new(int64(1)),
			CreateProtected:            new(false),
			LockBranchEnforcementLevel: new("off"),
			LockAllowsForkSync:         new(false),
		},
		Changes: &ProtectionChanges{
			LockBranchEnforcementLevel: &LockBranchEnforcementLevelChanges{From: new("everyone")},
			LockAllowsForkSync:         &LockAllowsForkSyncChanges{From: new(true)},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_IssueRelationships(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		messageType string
		payload     string
		want        any
	}{
		{
			name:        "sub_issue_added",
			messageType: "sub_issues",
			payload: `{
				"action": "sub_issue_added",
				"sub_issue_id": 1,
				"sub_issue": {"id": 1, "number": 10},
				"sub_issue_repo": {"full_name": "o/sub"},
				"parent_issue_id": 2,
				"parent_issue": {"id": 2, "number": 20},
				"organization": {"login": "o"},
				"repository": {"full_name": "o/parent"},
				"sender": {"login": "octocat"},
				"installation": {"id": 3}
			}`,
			want: &SubIssuesEvent{
				Action:        new("sub_issue_added"),
				SubIssueID:    new(int64(1)),
				SubIssue:      &Issue{ID: new(int64(1)), Number: new(10)},
				SubIssueRepo:  &Repository{FullName: new("o/sub")},
				ParentIssueID: new(int64(2)),
				ParentIssue:   &Issue{ID: new(int64(2)), Number: new(20)},
				Repo:          &Repository{FullName: new("o/parent")},
				Sender:        &User{Login: new("octocat")},
				Installation:  &Installation{ID: new(int64(3))},
				Org:           &Organization{Login: new("o")},
			},
		},
		{
			name:        "parent_issue_removed",
			messageType: "sub_issues",
			payload: `{
				"action": "parent_issue_removed",
				"sub_issue_id": 1,
				"parent_issue_id": 2,
				"parent_issue_repo": {"full_name": "o/parent"},
				"repository": {"full_name": "o/sub"}
			}`,
			want: &SubIssuesEvent{
				Action:          new("parent_issue_removed"),
				SubIssueID:      new(int64(1)),
				ParentIssueID:   new(int64(2)),
				ParentIssueRepo: &Repository{FullName: new("o/parent")},
				Repo:            &Repository{FullName: new("o/sub")},
			},
		},
		{
			name:        "blocked_by_added",
			messageType: "issue_dependencies",
			payload: `{
				"action": "blocked_by_added",
				"blocked_issue_id": 1,
				"blocked_issue": {"id": 1, "number": 10},
				"blocking_issue_id": 2,
				"blocking_issue": {"id": 2, "number": 20},
				"blocking_issue_repo": {"full_name": "o/blocking"},
				"organization": {"login": "o"},
				"repository": {"full_name": "o/blocked"},
				"sender": {"login": "octocat"},
				"installation": {"id": 3}
			}`,
			want: &IssueDependenciesEvent{
				Action:            new("blocked_by_added"),
				BlockedIssueID:    new(int64(1)),
				BlockedIssue:      &Issue{ID: new(int64(1)), Number: new(10)},
				BlockingIssueID:   new(int64(2)),
				BlockingIssue:     &Issue{ID: new(int64(2)), Number: new(20)},
				BlockingIssueRepo: &Repository{FullName: new("o/blocking")},
				Repo:              &Repository{FullName: new("o/blocked")},
				Sender:            &User{Login: new("octocat")},
				Installation:      &Installation{ID: new(int64(3))},
				Org:               &Organization{Login: new("o")},
			},
		},
		{
			name:        "blocking_removed",
			messageType: "issue_dependencies",
			payload: `{
				"action": "blocking_removed",
				"blocked_issue_id": 1,
				"blocked_issue_repo": {"full_name": "o/blocked"},
				"blocking_issue_id": 2,
				"repository": {"full_name": "o/blocking"}
			}`,
			want: &IssueDependenciesEvent{
				Action:           new("blocking_removed"),
				BlockedIssueID:   new(int64(1)),
				BlockedIssueRepo: &Repository{FullName: new("o/blocked")},
				BlockingIssueID:  new(int64(2)),
				Repo:             &Repository{FullName: new("o/blocking")},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
			}
		})
	}
}

func TestParseWebHook_OrganizationActions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		messageType string
		payload     string
		want        any
	}{
		{
			name:        "renamed",
			messageType: "organization",
			payload:     `{"action":"renamed","changes":{"login":{"from":"old-org"}},"organization":{"login":"new-org"}}`,
			want: &OrganizationEvent{
				Action:       new("renamed"),
				Changes:      &OrganizationChanges{Login: &OrganizationLoginChange{From: new("old-org")}},
				Organization: &Organization{Login: new("new-org")},
			},
		},
		{
			name:        "member_invited",
			messageType: "organization",
			payload:     `{"action":"member_invited","invitation":{"id":1},"user":{"login":"octocat"}}`,
			want: &OrganizationEvent{
				Action:     new("member_invited"),
				Invitation: &Invitation{ID: new(int64(1))},
				User:       &User{Login: new("octocat")},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_DeploymentWorkflow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		messageType string
		payload     string
		want        any
	}{
		{
			name:        "deployment",
			messageType: "deployment",
			payload:     `{"action":"created","deployment":{"id":1}}`,
			want: &DeploymentEvent{
				Action:     new("created"),
				Deployment: &Deployment{ID: new(int64(1))},
			},
		},
		{
			name:        "deployment_status",
			messageType: "deployment_status",
			payload:     `{"action":"created","check_run":{"id":1},"workflow":{"id":2},"workflow_run":{"id":3}}`,
			want: &DeploymentStatusEvent{
				Action:      new("created"),
				CheckRun:    &CheckRun{ID: new(int64(1))},
				Workflow:    &Workflow{ID: new(int64(2))},
				WorkflowRun: &WorkflowRun{ID: new(int64(3))},
			},
		},
		{
			name:        "deployment_protection_rule",
			messageType: "deployment_protection_rule",
			payload:     `{"action":"requested","sha":"abc123","ref":"main"}`,
			want: &DeploymentProtectionRuleEvent{
				Action: new("requested"),
				SHA:    new("abc123"),
				Ref:    new("main"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_PullRequestMilestone(t *testing.T) {
	t.Parallel()
	payload := `{"action":"demilestoned","number":1,"milestone":{"title":"v1.0"},"pull_request":{"milestone":null}}`

	got, err := ParseWebHook("pull_request", []byte(payload))
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}
	want := &PullRequestEvent{
		Action:      new("demilestoned"),
		Number:      new(1),
		Milestone:   &Milestone{Title: new("v1.0")},
		PullRequest: &PullRequest{},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, want))
	}
}

func TestParseWebHook_SecretScanningAlertAssignee(t *testing.T) {
	t.Parallel()
	payload := `{"action":"unassigned","alert":{"number":1},"assignee":{"login":"octocat"}}`

	got, err := ParseWebHook("secret_scanning_alert", []byte(payload))
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}
	want := &SecretScanningAlertEvent{
		Action:   new("unassigned"),
		Alert:    &SecretScanningAlert{Number: new(1)},
		Assignee: &User{Login: new("octocat")},
	}
	if !cmp.Equal(got, want) {
		t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, want))
	}
}

func TestParseWebHook_InstallationRepositoriesRequester(t *testing.T) {
	t.Parallel()
	payload := `{"action":"added","requester":{"login":"r"},"sender":{"login":"s"}}`

	got, err := ParseWebHook("installation_repositories", []byte(payload))
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &InstallationRepositoriesEvent{
		Action:    new("added"),
		Requester: &User{Login: new("r")},
		Sender:    &User{Login: new("s")},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_IssuesType(t *testing.T) {
	t.Parallel()
	payload := `{"action":"untyped","issue":{"number":1,"type":null},"type":{"id":2,"name":"Bug"}}`

	got, err := ParseWebHook("issues", []byte(payload))
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &IssuesEvent{
		Action: new("untyped"),
		Issue:  &Issue{Number: new(1)},
		Type:   &IssueType{ID: new(int64(2)), Name: new("Bug")},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_TeamNotificationSetting(t *testing.T) {
	t.Parallel()
	payload := `{
		"action": "edited",
		"changes": {"notification_setting": {"from": "notifications_enabled"}},
		"team": {"id": 1, "notification_setting": "notifications_disabled"}
	}`

	got, err := ParseWebHook("team", []byte(payload))
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &TeamEvent{
		Action: new("edited"),
		Changes: &TeamChange{
			NotificationSetting: &TeamNotificationSetting{From: new("notifications_enabled")},
		},
		Team: &Team{ID: new(int64(1)), NotificationSetting: new("notifications_disabled")},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_EditedChanges(t *testing.T) {
	t.Parallel()
	tests := []struct {
		messageType string
		payload     string
		want        any
	}{
		{
			messageType: "label",
			payload:     `{"action":"edited","changes":{"name":{"from":"bug"},"color":{"from":"cb1f00"},"description":{"from":"Broken"}}}`,
			want: &LabelEvent{
				Action: new("edited"),
				Changes: &EditChange{
					Name:        &EditName{From: new("bug")},
					Color:       &EditColor{From: new("cb1f00")},
					Description: &EditDescription{From: new("Broken")},
				},
			},
		},
		{
			messageType: "milestone",
			payload:     `{"action":"edited","changes":{"title":{"from":"v1"},"description":{"from":"First"},"due_on":{"from":"2026-12-01T08:00:00Z"}}}`,
			want: &MilestoneEvent{
				Action: new("edited"),
				Changes: &EditChange{
					Title:       &EditTitle{From: new("v1")},
					Description: &EditDescription{From: new("First")},
					DueOn:       &EditDueOn{From: new("2026-12-01T08:00:00Z")},
				},
			},
		},
		{
			messageType: "repository",
			payload:     `{"action":"edited","changes":{"description":{"from":null},"homepage":{"from":"https://example.com"}}}`,
			want: &RepositoryEvent{
				Action: new("edited"),
				Changes: &EditChange{
					Description: &EditDescription{},
					Homepage:    &EditHomepage{From: new("https://example.com")},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.messageType, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_TransferredIssue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		payload string
		want    *IssuesEvent
	}{
		{
			name:    "transferred",
			payload: `{"action":"transferred","changes":{"new_issue":{"number":4},"new_repository":{"full_name":"o/new"}}}`,
			want: &IssuesEvent{
				Action: new("transferred"),
				Changes: &EditChange{
					NewIssue:      &Issue{Number: new(4)},
					NewRepository: &Repository{FullName: new("o/new")},
				},
			},
		},
		{
			name:    "opened by a transfer",
			payload: `{"action":"opened","changes":{"old_issue":{"number":1},"old_repository":{"full_name":"o/old"}}}`,
			want: &IssuesEvent{
				Action: new("opened"),
				Changes: &EditChange{
					OldIssue:      &Issue{Number: new(1)},
					OldRepository: &Repository{FullName: new("o/old")},
				},
			},
		},
		{
			name:    "opened by a transfer with a null old issue",
			payload: `{"action":"opened","changes":{"old_issue":null,"old_repository":{"full_name":"o/old"}}}`,
			want: &IssuesEvent{
				Action:  new("opened"),
				Changes: &EditChange{OldRepository: &Repository{FullName: new("o/old")}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook("issues", []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, any(tt.want)) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, any(tt.want)))
			}
		})
	}
}

func TestParseWebHook_IssueStatusChanged(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		payload string
		want    *IssuesEvent
	}{
		{
			name: "closed by the change",
			payload: `{
				"action": "status_changed",
				"issue": {"number": 1, "state": "closed", "status": {"id": 7, "name": "Not planned", "category": "not_planned"}},
				"status": {"id": 7, "name": "Not planned", "category": "not_planned"},
				"changes": {
					"status": {"from": {"id": 4, "name": "In progress", "category": "started"}},
					"state": {"from": "open"},
					"state_reason": {"from": "reopened"}
				}
			}`,
			want: &IssuesEvent{
				Action: new("status_changed"),
				Issue: &Issue{
					Number: new(1),
					State:  new("closed"),
					Status: &PlanningStatus{ID: new(int64(7)), Name: new("Not planned"), Category: new("not_planned")},
				},
				Status: &PlanningStatus{ID: new(int64(7)), Name: new("Not planned"), Category: new("not_planned")},
				Changes: &EditChange{
					Status:      &EditStatus{From: &PlanningStatus{ID: new(int64(4)), Name: new("In progress"), Category: new("started")}},
					State:       &EditState{From: new("open")},
					StateReason: &EditStateReason{From: new("reopened")},
				},
			},
		},
		{
			name: "without an earlier status",
			payload: `{
				"action": "status_changed",
				"issue": {"number": 1, "status": {"id": 2, "name": "Backlog", "category": "backlog"}},
				"status": {"id": 2, "name": "Backlog", "category": "backlog"},
				"changes": {"status": {"from": null}}
			}`,
			want: &IssuesEvent{
				Action:  new("status_changed"),
				Issue:   &Issue{Number: new(1), Status: &PlanningStatus{ID: new(int64(2)), Name: new("Backlog"), Category: new("backlog")}},
				Status:  &PlanningStatus{ID: new(int64(2)), Name: new("Backlog"), Category: new("backlog")},
				Changes: &EditChange{Status: &EditStatus{}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook("issues", []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, any(tt.want)) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, any(tt.want)))
			}
		})
	}
}

func TestParseWebHook_IssueField(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		payload string
		want    *IssuesEvent
	}{
		{
			name: "single select value updated",
			payload: `{
				"action": "field_added",
				"issue": {"number": 1},
				"issue_field": {"id": 10, "name": "Priority", "field_type": "single_select"},
				"issue_field_value": {
					"id": 20,
					"value_id": 31,
					"option": {"id": 31, "name": "High", "color": "red", "description": "Do it first"}
				},
				"changes": {
					"issue_field_value": {
						"from": {
							"id": 20,
							"value_id": 32,
							"option": {"id": 32, "name": "Low", "color": "gray", "description": null}
						}
					}
				}
			}`,
			want: &IssuesEvent{
				Action:     new("field_added"),
				Issue:      &Issue{Number: new(1)},
				IssueField: &IssuesEventField{ID: new(int64(10)), Name: new("Priority"), FieldType: new("single_select")},
				IssueFieldValue: &IssuesEventFieldValue{
					ID:      new(int64(20)),
					ValueID: new(int64(31)),
					Option: &IssuesEventFieldOption{
						ID: new(int64(31)), Name: new("High"), Color: new("red"), Description: new("Do it first"),
					},
				},
				Changes: &EditChange{IssueFieldValue: &EditIssueFieldValue{From: &IssuesEventFieldValue{
					ID:      new(int64(20)),
					ValueID: new(int64(32)),
					Option:  &IssuesEventFieldOption{ID: new(int64(32)), Name: new("Low"), Color: new("gray")},
				}}},
			},
		},
		{
			name: "multi select value set",
			payload: `{
				"action": "field_added",
				"issue_field": {"id": 11, "name": "Platforms", "field_type": "multi_select"},
				"issue_field_value": {
					"id": 21,
					"value_ids": [41, 42],
					"options": [{"id": 41, "name": "Linux", "color": "blue"}, {"id": 42, "name": "macOS", "color": "green"}]
				}
			}`,
			want: &IssuesEvent{
				Action:     new("field_added"),
				IssueField: &IssuesEventField{ID: new(int64(11)), Name: new("Platforms"), FieldType: new("multi_select")},
				IssueFieldValue: &IssuesEventFieldValue{
					ID:       new(int64(21)),
					ValueIDs: []int64{41, 42},
					Options: []*IssuesEventFieldOption{
						{ID: new(int64(41)), Name: new("Linux"), Color: new("blue")},
						{ID: new(int64(42)), Name: new("macOS"), Color: new("green")},
					},
				},
			},
		},
		{
			name: "number cleared",
			payload: `{
				"action": "field_removed",
				"issue_field": {"id": 12, "name": "Estimate", "field_type": "number"},
				"issue_field_value": {"id": 22, "value": 2.5}
			}`,
			want: &IssuesEvent{
				Action:          new("field_removed"),
				IssueField:      &IssuesEventField{ID: new(int64(12)), Name: new("Estimate"), FieldType: new("number")},
				IssueFieldValue: &IssuesEventFieldValue{ID: new(int64(22)), Value: 2.5},
			},
		},
		{
			name: "date set",
			payload: `{
				"action": "field_added",
				"issue_field": {"id": 13, "name": "Due", "field_type": "date"},
				"issue_field_value": {"id": 23, "value": "2026-12-31"}
			}`,
			want: &IssuesEvent{
				Action:          new("field_added"),
				IssueField:      &IssuesEventField{ID: new(int64(13)), Name: new("Due"), FieldType: new("date")},
				IssueFieldValue: &IssuesEventFieldValue{ID: new(int64(23)), Value: "2026-12-31"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook("issues", []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, any(tt.want)) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, any(tt.want)))
			}
		})
	}
}

func TestParseWebHook_Sponsorship(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		payload string
		want    *SponsorshipEvent
	}{
		{
			name: "created",
			payload: `{
				"action": "created",
				"sponsorship": {
					"node_id": "MDExOlNwb25zb3JzaGlwMQ==",
					"created_at": "2019-12-20T19:24:46+00:00",
					"sponsorable": {"login": "octocat", "id": 5},
					"maintainer": {"login": "hubot", "id": 3},
					"sponsor": {"login": "monalisa", "id": 2},
					"privacy_level": "public",
					"tier": {
						"node_id": "MDEyOlNwb25zb3JzVGllcjE=",
						"monthly_price_in_cents": 500,
						"name": "$5 a month"
					}
				},
				"enterprise": {"id": 1, "slug": "e"},
				"sender": {"login": "monalisa", "id": 2}
			}`,
			want: &SponsorshipEvent{
				Action: new("created"),
				Sponsorship: &Sponsorship{
					NodeID:       "MDExOlNwb25zb3JzaGlwMQ==",
					CreatedAt:    Timestamp{time.Date(2019, time.December, 20, 19, 24, 46, 0, time.UTC)},
					Sponsorable:  &User{Login: new("octocat"), ID: new(int64(5))},
					Maintainer:   &User{Login: new("hubot"), ID: new(int64(3))},
					Sponsor:      &User{Login: new("monalisa"), ID: new(int64(2))},
					PrivacyLevel: "public",
					Tier: &SponsorshipTier{
						NodeID:              new("MDEyOlNwb25zb3JzVGllcjE="),
						MonthlyPriceInCents: new(500),
						Name:                new("$5 a month"),
					},
				},
				Enterprise: &Enterprise{ID: new(1), Slug: new("e")},
				Sender:     &User{Login: new("monalisa"), ID: new(int64(2))},
			},
		},
		{
			name: "pending_tier_change",
			payload: `{
				"action": "pending_tier_change",
				"effective_date": "2019-12-30T00:00:00+00:00",
				"changes": {
					"tier": {
						"from": {
							"node_id": "MDEyOlNwb25zb3JzVGllcjI=",
							"created_at": "2019-12-20T19:26:26Z",
							"description": "bar",
							"monthly_price_in_cents": 1000,
							"monthly_price_in_dollars": 10,
							"name": "$10 a month",
							"is_one_time": false,
							"is_custom_amount": false
						}
					}
				}
			}`,
			want: &SponsorshipEvent{
				Action:        new("pending_tier_change"),
				EffectiveDate: new("2019-12-30T00:00:00+00:00"),
				Changes: &SponsorshipChanges{
					Tier: &SponsorshipTierChange{
						From: &SponsorshipTier{
							NodeID:                new("MDEyOlNwb25zb3JzVGllcjI="),
							CreatedAt:             &Timestamp{time.Date(2019, time.December, 20, 19, 26, 26, 0, time.UTC)},
							Description:           new("bar"),
							MonthlyPriceInCents:   new(1000),
							MonthlyPriceInDollars: new(10),
							Name:                  new("$10 a month"),
							IsOneTime:             new(false),
							IsCustomAmount:        new(false),
						},
					},
				},
			},
		},
		{
			name:    "edited",
			payload: `{"action":"edited","changes":{"privacy_level":{"from":"private"}}}`,
			want: &SponsorshipEvent{
				Action: new("edited"),
				Changes: &SponsorshipChanges{
					PrivacyLevel: &SponsorshipPrivacyLevelChange{From: new("private")},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook("sponsorship", []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_ProjectV2ItemChanges(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		changes string
		want    *ProjectV2ItemChange
	}{
		"edited": {
			changes: `{"body":{"from":"old","to":"new"}}`,
			want:    &ProjectV2ItemChange{Body: &ProjectV2ItemValueChange{From: new("old"), To: new("new")}},
		},
		"converted": {
			changes: `{"content_type":{"from":"DraftIssue","to":"Issue"}}`,
			want:    &ProjectV2ItemChange{ContentType: &ProjectV2ItemValueChange{From: new("DraftIssue"), To: new("Issue")}},
		},
		"reordered": {
			changes: `{"previous_projects_v2_item_node_id":{"from":"PVTI_1","to":null}}`,
			want:    &ProjectV2ItemChange{PreviousProjectsV2ItemNodeID: &ProjectV2ItemValueChange{From: new("PVTI_1")}},
		},
	}
	for action, test := range tests {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			payload := fmt.Sprintf(`{"action":%q,"changes":%v}`, action, test.changes)
			got, err := ParseWebHook("projects_v2_item", []byte(payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			want := &ProjectV2ItemEvent{Action: new(action), Changes: test.want}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
			}
		})
	}
}

func TestParseWebHook_DeploymentReviewRequestor(t *testing.T) {
	t.Parallel()
	payload := []byte(`{"action":"requested","environment":"production","requestor":{"login":"octocat","id":1}}`)

	got, err := ParseWebHook("deployment_review", payload)
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &DeploymentReviewEvent{
		Action:      new("requested"),
		Environment: new("production"),
		Requestor:   &User{Login: new("octocat"), ID: new(int64(1))},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_HeadCommit(t *testing.T) {
	t.Parallel()
	headCommit := &HeadCommit{
		ID:        new("ec26c3e"),
		TreeID:    new("31b122c"),
		Message:   new("Update README.md"),
		Timestamp: &Timestamp{time.Date(2019, time.May, 15, 15, 20, 30, 0, time.UTC)},
		Author:    &CommitAuthor{Name: new("Codertocat")},
		Committer: &CommitAuthor{Name: new("Codertocat")},
	}
	const headCommitJSON = `{"id":"ec26c3e","tree_id":"31b122c","message":"Update README.md","timestamp":"2019-05-15T15:20:30Z","author":{"name":"Codertocat"},"committer":{"name":"Codertocat"}}`

	tests := []struct {
		messageType string
		payload     string
		want        any
	}{
		{
			messageType: "check_suite",
			payload:     `{"action":"completed","check_suite":{"id":1,"head_commit":` + headCommitJSON + `}}`,
			want: &CheckSuiteEvent{
				Action:     new("completed"),
				CheckSuite: &CheckSuite{ID: new(int64(1)), HeadCommit: headCommit},
			},
		},
		{
			messageType: "merge_group",
			payload:     `{"action":"checks_requested","merge_group":{"head_sha":"ec26c3e","head_commit":` + headCommitJSON + `}}`,
			want: &MergeGroupEvent{
				Action:     new("checks_requested"),
				MergeGroup: &MergeGroup{HeadSHA: new("ec26c3e"), HeadCommit: headCommit},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.messageType, func(t *testing.T) {
			t.Parallel()
			got, err := ParseWebHook(tt.messageType, []byte(tt.payload))
			if err != nil {
				t.Fatalf("ParseWebHook returned error: %v", err)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("ParseWebHook() diff (-got +want):\n%v", cmp.Diff(got, tt.want))
			}
		})
	}
}

func TestParseWebHook_ProjectV2StatusUpdateEvent(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"action": "edited",
		"changes": {
			"body": {"from": "Going well", "to": "Two weeks late"},
			"status": {"from": "ON_TRACK", "to": "AT_RISK"},
			"start_date": {"from": null, "to": "2026-01-05"},
			"target_date": {"from": "2026-02-02", "to": null}
		},
		"projects_v2_status_update": {
			"id": 1,
			"node_id": "PVTSU_1",
			"project_node_id": "PVT_1",
			"status": "AT_RISK",
			"start_date": "2026-01-05",
			"target_date": null,
			"body": "Two weeks late"
		},
		"organization": {"login": "o"},
		"sender": {"login": "octocat"},
		"installation": {"id": 2}
	}`)

	got, err := ParseWebHook("projects_v2_status_update", payload)
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &ProjectV2StatusUpdateEvent{
		Action: new("edited"),
		Changes: &ProjectV2StatusUpdateChanges{
			Body:       &ProjectV2StatusUpdateValueChange{From: new("Going well"), To: new("Two weeks late")},
			Status:     &ProjectV2StatusUpdateValueChange{From: new("ON_TRACK"), To: new("AT_RISK")},
			StartDate:  &ProjectV2StatusUpdateValueChange{To: new("2026-01-05")},
			TargetDate: &ProjectV2StatusUpdateValueChange{From: new("2026-02-02")},
		},
		ProjectsV2StatusUpdate: &ProjectV2StatusUpdate{
			ID:            new(int64(1)),
			NodeID:        new("PVTSU_1"),
			ProjectNodeID: new("PVT_1"),
			Status:        new("AT_RISK"),
			StartDate:     new("2026-01-05"),
			Body:          new("Two weeks late"),
		},
		Org:          &Organization{Login: new("o")},
		Sender:       &User{Login: new("octocat")},
		Installation: &Installation{ID: new(int64(2))},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_OrganizationCustomPropertyEvent(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"action": "updated",
		"definition": {
			"property_name": "cost_center",
			"url": "https://api.github.com/enterprises/e/org-properties/schema/cost_center",
			"source_type": "enterprise",
			"value_type": "single_select",
			"required": true,
			"default_value": "research",
			"description": "Who pays",
			"allowed_values": ["research", "sales"],
			"values_editable_by": "enterprise_actors"
		},
		"enterprise": {"slug": "e"},
		"sender": {"login": "octocat"},
		"installation": {"id": 2}
	}`)

	got, err := ParseWebHook("organization_custom_property", payload)
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &OrganizationCustomPropertyEvent{
		Action: new("updated"),
		Definition: &CustomProperty{
			PropertyName:     new("cost_center"),
			URL:              new("https://api.github.com/enterprises/e/org-properties/schema/cost_center"),
			SourceType:       new("enterprise"),
			ValueType:        PropertyValueTypeSingleSelect,
			Required:         new(true),
			DefaultValue:     "research",
			Description:      new("Who pays"),
			AllowedValues:    []string{"research", "sales"},
			ValuesEditableBy: new("enterprise_actors"),
		},
		Enterprise:   &Enterprise{Slug: new("e")},
		Sender:       &User{Login: new("octocat")},
		Installation: &Installation{ID: new(int64(2))},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}

func TestParseWebHook_OrganizationCustomPropertyValuesEvent(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"action": "updated",
		"new_property_values": [
			{"property_name": "cost_center", "value": "sales"},
			{"property_name": "regions", "value": ["emea", "apac"]}
		],
		"old_property_values": [{"property_name": "cost_center", "value": null}],
		"organization": {"login": "o"},
		"enterprise": {"slug": "e"},
		"sender": {"login": "octocat"},
		"installation": {"id": 2}
	}`)

	got, err := ParseWebHook("organization_custom_property_values", payload)
	if err != nil {
		t.Fatalf("ParseWebHook returned error: %v", err)
	}

	want := &OrganizationCustomPropertyValuesEvent{
		Action: new("updated"),
		NewPropertyValues: []*CustomPropertyValue{
			{PropertyName: "cost_center", Value: "sales"},
			{PropertyName: "regions", Value: []string{"emea", "apac"}},
		},
		OldPropertyValues: []*CustomPropertyValue{{PropertyName: "cost_center"}},
		Org:               &Organization{Login: new("o")},
		Enterprise:        &Enterprise{Slug: new("e")},
		Sender:            &User{Login: new("octocat")},
		Installation:      &Installation{ID: new(int64(2))},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseWebHook mismatch (-want +got):\n%v", diff)
	}
}
