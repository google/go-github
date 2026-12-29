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

func TestBillingService_ListOrganizationBudgets(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/organizations/o/settings/billing/budgets", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"scope": "user", "user": "octocat", "page": "2", "per_page": "10"})
		fmt.Fprint(w, `{"budgets":[{"id":"b1","budget_type":"BundlePricing","budget_product_sku":"ai_credits","budget_scope":"user","budget_amount":100,"prevent_further_usage":true,"budget_alerting":{"will_alert":true,"alert_recipients":["mona"]},"user":"octocat","consumed_amount":42.5,"budget_thresholds":{"75":{"userCount":3}},"expires_at":"2027-01-31"}],"user":"octocat","effective_budget":{"id":"b1","budget_amount":100,"consumed_amount":42.5},"has_next_page":false,"total_count":1}`)
	})

	ctx := t.Context()
	opts := &ListOrganizationBudgetsOptions{
		Scope:       "user",
		User:        "octocat",
		ListOptions: ListOptions{Page: 2, PerPage: 10},
	}
	budgets, _, err := client.Billing.ListOrganizationBudgets(ctx, "o", opts)
	if err != nil {
		t.Errorf("Billing.ListOrganizationBudgets returned error: %v", err)
	}

	want := &OrganizationBudgetList{
		Budgets: []*OrganizationBudget{{
			ID:                  "b1",
			BudgetType:          "BundlePricing",
			BudgetProductSKU:    "ai_credits",
			BudgetScope:         "user",
			BudgetAmount:        100,
			PreventFurtherUsage: true,
			BudgetAlerting:      &OrganizationBudgetAlerting{WillAlert: true, AlertRecipients: []string{"mona"}},
			User:                new("octocat"),
			ConsumedAmount:      new(42.5),
			BudgetThresholds:    map[string]*OrganizationBudgetThreshold{"75": {UserCount: 3}},
			ExpiresAt:           new("2027-01-31"),
		}},
		User:            new("octocat"),
		EffectiveBudget: &OrganizationEffectiveBudget{ID: "b1", BudgetAmount: 100, ConsumedAmount: 42.5},
		HasNextPage:     new(false),
		TotalCount:      new(1),
	}
	if diff := cmp.Diff(want, budgets); diff != "" {
		t.Errorf("Billing.ListOrganizationBudgets mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListOrganizationBudgets"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Billing.ListOrganizationBudgets(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Billing.ListOrganizationBudgets(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestBillingService_GetOrganizationBudget(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/organizations/o/settings/billing/budgets/b1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"id":"b1","budget_type":"BundlePricing","budget_product_sku":"ai_credits","budget_scope":"user","budget_amount":100,"prevent_further_usage":true,"budget_alerting":{"will_alert":true,"alert_recipients":["mona"]},"user":"octocat","consumed_amount":42.5,"budget_entity_name":"e","budget_thresholds":{"75":["octocat"]},"has_next_page":true}`)
	})

	ctx := t.Context()
	budget, _, err := client.Billing.GetOrganizationBudget(ctx, "o", "b1")
	if err != nil {
		t.Errorf("Billing.GetOrganizationBudget returned error: %v", err)
	}

	want := &OrganizationBudgetDetails{
		ID:                  "b1",
		BudgetType:          "BundlePricing",
		BudgetProductSKU:    "ai_credits",
		BudgetScope:         "user",
		BudgetAmount:        100,
		PreventFurtherUsage: true,
		BudgetAlerting:      &OrganizationBudgetAlerting{WillAlert: true, AlertRecipients: []string{"mona"}},
		User:                new("octocat"),
		ConsumedAmount:      new(42.5),
		BudgetEntityName:    "e",
		BudgetThresholds:    map[string][]string{"75": {"octocat"}},
		HasNextPage:         new(true),
	}
	if diff := cmp.Diff(want, budget); diff != "" {
		t.Errorf("Billing.GetOrganizationBudget mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetOrganizationBudget"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Billing.GetOrganizationBudget(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Billing.GetOrganizationBudget(ctx, "o", "b1")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestBillingService_CreateOrganizationBudget(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreateOrganizationBudgetRequest{
		BudgetAmount:        new(0),
		PreventFurtherUsage: new(false),
		BudgetScope:         new("user"),
		BudgetType:          new("BundlePricing"),
		BudgetProductSKU:    new("ai_credits"),
		User:                new("octocat"),
		ExpiresAt:           new("2027-01-31"),
	}

	mux.HandleFunc("/organizations/o/settings/billing/budgets", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"budget_amount":0,"prevent_further_usage":false,"budget_scope":"user","budget_type":"BundlePricing","budget_product_sku":"ai_credits","user":"octocat","expires_at":"2027-01-31"}`)
		fmt.Fprint(w, `{"message":"m","budget":{"id":"b1","budget_type":"BundlePricing","budget_product_sku":"ai_credits","budget_scope":"user","budget_amount":100,"prevent_further_usage":true,"budget_alerting":{"will_alert":true,"alert_recipients":["mona"]},"user":"octocat","consumed_amount":42.5,"budget_thresholds":{"75":{"userCount":3}},"expires_at":"2027-01-31"}}`)
	})

	ctx := t.Context()
	budget, _, err := client.Billing.CreateOrganizationBudget(ctx, "o", input)
	if err != nil {
		t.Errorf("Billing.CreateOrganizationBudget returned error: %v", err)
	}

	want := &OrganizationBudgetResponse{Message: "m", Budget: &OrganizationBudget{
		ID:                  "b1",
		BudgetType:          "BundlePricing",
		BudgetProductSKU:    "ai_credits",
		BudgetScope:         "user",
		BudgetAmount:        100,
		PreventFurtherUsage: true,
		BudgetAlerting:      &OrganizationBudgetAlerting{WillAlert: true, AlertRecipients: []string{"mona"}},
		User:                new("octocat"),
		ConsumedAmount:      new(42.5),
		BudgetThresholds:    map[string]*OrganizationBudgetThreshold{"75": {UserCount: 3}},
		ExpiresAt:           new("2027-01-31"),
	}}
	if diff := cmp.Diff(want, budget); diff != "" {
		t.Errorf("Billing.CreateOrganizationBudget mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateOrganizationBudget"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Billing.CreateOrganizationBudget(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Billing.CreateOrganizationBudget(ctx, "o", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestBillingService_UpdateOrganizationBudget(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateOrganizationBudgetRequest{
		BudgetAmount:   new(100),
		BudgetAlerting: &OrganizationBudgetAlertingRequest{WillAlert: new(false), AlertRecipients: []string{}},
	}

	mux.HandleFunc("/organizations/o/settings/billing/budgets/b1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"budget_amount":100,"budget_alerting":{"will_alert":false,"alert_recipients":[]}}`)
		fmt.Fprint(w, `{"message":"m","budget":{"id":"b1","budget_type":"BundlePricing","budget_product_sku":"ai_credits","budget_scope":"user","budget_amount":100,"prevent_further_usage":true,"budget_alerting":{"will_alert":true,"alert_recipients":["mona"]},"user":"octocat","consumed_amount":42.5,"budget_thresholds":{"75":{"userCount":3}},"expires_at":"2027-01-31"}}`)
	})

	ctx := t.Context()
	budget, _, err := client.Billing.UpdateOrganizationBudget(ctx, "o", "b1", input)
	if err != nil {
		t.Errorf("Billing.UpdateOrganizationBudget returned error: %v", err)
	}

	want := &OrganizationBudgetResponse{Message: "m", Budget: &OrganizationBudget{
		ID:                  "b1",
		BudgetType:          "BundlePricing",
		BudgetProductSKU:    "ai_credits",
		BudgetScope:         "user",
		BudgetAmount:        100,
		PreventFurtherUsage: true,
		BudgetAlerting:      &OrganizationBudgetAlerting{WillAlert: true, AlertRecipients: []string{"mona"}},
		User:                new("octocat"),
		ConsumedAmount:      new(42.5),
		BudgetThresholds:    map[string]*OrganizationBudgetThreshold{"75": {UserCount: 3}},
		ExpiresAt:           new("2027-01-31"),
	}}
	if diff := cmp.Diff(want, budget); diff != "" {
		t.Errorf("Billing.UpdateOrganizationBudget mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateOrganizationBudget"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Billing.UpdateOrganizationBudget(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Billing.UpdateOrganizationBudget(ctx, "o", "b1", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestBillingService_DeleteOrganizationBudget(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/organizations/o/settings/billing/budgets/b1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		fmt.Fprint(w, `{"message":"m","id":"b1"}`)
	})

	ctx := t.Context()
	deleted, _, err := client.Billing.DeleteOrganizationBudget(ctx, "o", "b1")
	if err != nil {
		t.Errorf("Billing.DeleteOrganizationBudget returned error: %v", err)
	}

	want := &OrganizationDeleteBudgetResponse{Message: "m", ID: "b1"}
	if diff := cmp.Diff(want, deleted); diff != "" {
		t.Errorf("Billing.DeleteOrganizationBudget mismatch (-want +got):\n%v", diff)
	}

	const methodName = "DeleteOrganizationBudget"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Billing.DeleteOrganizationBudget(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Billing.DeleteOrganizationBudget(ctx, "o", "b1")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
