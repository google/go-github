// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// OrganizationBudgetAlerting represents the alerting settings of an organization budget.
type OrganizationBudgetAlerting struct {
	WillAlert bool `json:"will_alert"`
	// AlertRecipients are the logins of the users who receive alerts.
	AlertRecipients []string `json:"alert_recipients"`
}

// OrganizationBudget represents a budget of an organization.
type OrganizationBudget struct {
	ID string `json:"id"`
	// BudgetType is the type of pricing for the budget, such as ProductPricing or SkuPricing.
	BudgetType       string `json:"budget_type"`
	BudgetProductSKU string `json:"budget_product_sku"`
	// BudgetScope is the scope of the budget. Possible values are: enterprise, organization, repository,
	// cost_center, multi_user_customer, multi_user_cost_center, user.
	BudgetScope      string  `json:"budget_scope"`
	BudgetEntityName *string `json:"budget_entity_name,omitempty"`
	// BudgetAmount is the budget amount in whole dollars, or the number of licenses for license-based products.
	BudgetAmount        int                         `json:"budget_amount"`
	PreventFurtherUsage bool                        `json:"prevent_further_usage"`
	BudgetAlerting      *OrganizationBudgetAlerting `json:"budget_alerting"`
	// User is the login of the user when BudgetScope is user.
	User *string `json:"user,omitempty"`
	// ConsumedAmount is the amount consumed for a user-scoped budget,
	// or for a multi-user budget when filtering by user.
	ConsumedAmount *float64 `json:"consumed_amount,omitempty"`
	// BudgetThresholds is the number of users who reached each consumption threshold, keyed by threshold percentage.
	BudgetThresholds map[string]*OrganizationBudgetThreshold `json:"budget_thresholds,omitempty"`
	// ExpiresAt is the date the budget will expire in YYYY-MM-DD format.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

// OrganizationBudgetThreshold represents the number of users who reached a consumption threshold.
type OrganizationBudgetThreshold struct {
	UserCount int `json:"userCount"`
}

// OrganizationBudgetDetails represents a single budget of an organization.
// Unlike [OrganizationBudget], it has the logins of the users who reached each consumption threshold.
type OrganizationBudgetDetails struct {
	ID string `json:"id"`
	// BudgetType is the type of pricing for the budget, such as ProductPricing or SkuPricing.
	BudgetType       string `json:"budget_type"`
	BudgetProductSKU string `json:"budget_product_sku"`
	// BudgetScope is the scope of the budget. Possible values are: enterprise, organization, repository,
	// cost_center, multi_user_customer, multi_user_cost_center, user.
	BudgetScope      string `json:"budget_scope"`
	BudgetEntityName string `json:"budget_entity_name"`
	// BudgetAmount is the budget amount in whole dollars, or the number of licenses for license-based products.
	BudgetAmount        int                         `json:"budget_amount"`
	PreventFurtherUsage bool                        `json:"prevent_further_usage"`
	BudgetAlerting      *OrganizationBudgetAlerting `json:"budget_alerting"`
	// User is the login of the user when BudgetScope is user.
	User *string `json:"user,omitempty"`
	// ConsumedAmount is the current usage amount counted toward the budget.
	ConsumedAmount *float64 `json:"consumed_amount,omitempty"`
	// BudgetThresholds are the logins of the users who reached each consumption threshold, keyed by threshold percentage.
	BudgetThresholds map[string][]string `json:"budget_thresholds,omitempty"`
	// HasNextPage is whether additional user states are available for the budget thresholds.
	HasNextPage *bool `json:"has_next_page,omitempty"`
}

// OrganizationEffectiveBudget represents the budget that applies to a user in an organization.
type OrganizationEffectiveBudget struct {
	ID             string  `json:"id"`
	BudgetAmount   int     `json:"budget_amount"`
	ConsumedAmount float64 `json:"consumed_amount"`
}

// OrganizationBudgetList represents a list of the budgets of an organization.
type OrganizationBudgetList struct {
	Budgets []*OrganizationBudget `json:"budgets"`
	// User and EffectiveBudget are only present when the budgets are filtered by user.
	User            *string                      `json:"user,omitempty"`
	EffectiveBudget *OrganizationEffectiveBudget `json:"effective_budget,omitempty"`
	HasNextPage     *bool                        `json:"has_next_page,omitempty"`
	TotalCount      *int                         `json:"total_count,omitempty"`
}

// ListOrganizationBudgetsOptions specifies the optional parameters to the
// BillingService.ListOrganizationBudgets method.
type ListOrganizationBudgetsOptions struct {
	// Scope filters budgets by their scope. Possible values are: organization, repository, multi_user_customer, user.
	Scope string `url:"scope,omitempty"`
	// User filters the consumed amount details of the budgets by the login of a user.
	User string `url:"user,omitempty"`

	ListOptions
}

// OrganizationBudgetAlertingRequest represents the alerting settings
// in a request to create or update an organization budget.
type OrganizationBudgetAlertingRequest struct {
	WillAlert *bool `json:"will_alert,omitempty"`
	// AlertRecipients are the logins of the users who receive alerts.
	AlertRecipients []string `json:"alert_recipients,omitzero"`
}

// CreateOrganizationBudgetRequest represents a request to create an organization budget.
type CreateOrganizationBudgetRequest struct {
	// BudgetAmount is the budget amount in whole dollars, or the number of licenses for license-based products.
	BudgetAmount *int `json:"budget_amount,omitempty"`
	// PreventFurtherUsage is whether to prevent additional spending once the budget is exceeded.
	PreventFurtherUsage *bool                              `json:"prevent_further_usage,omitempty"`
	BudgetAlerting      *OrganizationBudgetAlertingRequest `json:"budget_alerting,omitempty"`
	// BudgetScope is the scope of the budget. Possible values are: organization, repository, multi_user_customer, user.
	BudgetScope *string `json:"budget_scope,omitempty"`
	// BudgetEntityName is the repository name, or owner/repo, when BudgetScope is repository.
	BudgetEntityName *string `json:"budget_entity_name,omitempty"`
	// BudgetType is the type of pricing for the budget. Possible values are: BundlePricing, ProductPricing, SkuPricing.
	BudgetType *string `json:"budget_type,omitempty"`
	// BudgetProductSKU is the product or SKU that the budget covers.
	BudgetProductSKU *string `json:"budget_product_sku,omitempty"`
	// User is the login of the user. It is required when BudgetScope is user.
	User *string `json:"user,omitempty"`
	// ExpiresAt is the date the budget will expire in YYYY-MM-DD format.
	// It is only supported when BudgetScope is user.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

// UpdateOrganizationBudgetRequest represents a request to update an organization budget.
type UpdateOrganizationBudgetRequest struct {
	// BudgetAmount is the budget amount in whole dollars, or the number of licenses for license-based products.
	BudgetAmount *int `json:"budget_amount,omitempty"`
	// PreventFurtherUsage is whether to prevent additional spending once the budget is exceeded.
	PreventFurtherUsage *bool                              `json:"prevent_further_usage,omitempty"`
	BudgetAlerting      *OrganizationBudgetAlertingRequest `json:"budget_alerting,omitempty"`
	// ExpiresAt is the date the budget will expire in YYYY-MM-DD format.
	// It is only supported for user-scoped budgets.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

// OrganizationBudgetResponse represents the response when creating or updating an organization budget.
type OrganizationBudgetResponse struct {
	Message string              `json:"message"`
	Budget  *OrganizationBudget `json:"budget"`
}

// OrganizationDeleteBudgetResponse represents the response when deleting an organization budget.
type OrganizationDeleteBudgetResponse struct {
	Message string `json:"message"`
	ID      string `json:"id"`
}

// ListOrganizationBudgets lists all budgets of an organization.
//
// GitHub API docs: https://docs.github.com/rest/billing/budgets?apiVersion=2022-11-28#get-all-budgets-for-an-organization
//
//meta:operation GET /organizations/{org}/settings/billing/budgets
func (s *BillingService) ListOrganizationBudgets(ctx context.Context, org string, opts *ListOrganizationBudgetsOptions) (*OrganizationBudgetList, *Response, error) {
	u := fmt.Sprintf("organizations/%v/settings/billing/budgets", org)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var budgets *OrganizationBudgetList
	resp, err := s.client.Do(req, &budgets)
	if err != nil {
		return nil, resp, err
	}

	return budgets, resp, nil
}

// GetOrganizationBudget gets a budget of an organization.
//
// GitHub API docs: https://docs.github.com/rest/billing/budgets?apiVersion=2022-11-28#get-a-budget-by-id-for-an-organization
//
//meta:operation GET /organizations/{org}/settings/billing/budgets/{budget_id}
func (s *BillingService) GetOrganizationBudget(ctx context.Context, org, budgetID string) (*OrganizationBudgetDetails, *Response, error) {
	u := fmt.Sprintf("organizations/%v/settings/billing/budgets/%v", org, budgetID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var budget *OrganizationBudgetDetails
	resp, err := s.client.Do(req, &budget)
	if err != nil {
		return nil, resp, err
	}

	return budget, resp, nil
}

// CreateOrganizationBudget creates a budget for an organization.
//
// GitHub API docs: https://docs.github.com/rest/billing/budgets?apiVersion=2022-11-28#create-a-budget-for-an-organization
//
//meta:operation POST /organizations/{org}/settings/billing/budgets
func (s *BillingService) CreateOrganizationBudget(ctx context.Context, org string, body CreateOrganizationBudgetRequest) (*OrganizationBudgetResponse, *Response, error) {
	u := fmt.Sprintf("organizations/%v/settings/billing/budgets", org)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var budget *OrganizationBudgetResponse
	resp, err := s.client.Do(req, &budget)
	if err != nil {
		return nil, resp, err
	}

	return budget, resp, nil
}

// UpdateOrganizationBudget updates a budget of an organization.
//
// GitHub API docs: https://docs.github.com/rest/billing/budgets?apiVersion=2022-11-28#update-a-budget-for-an-organization
//
//meta:operation PATCH /organizations/{org}/settings/billing/budgets/{budget_id}
func (s *BillingService) UpdateOrganizationBudget(ctx context.Context, org, budgetID string, body UpdateOrganizationBudgetRequest) (*OrganizationBudgetResponse, *Response, error) {
	u := fmt.Sprintf("organizations/%v/settings/billing/budgets/%v", org, budgetID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var budget *OrganizationBudgetResponse
	resp, err := s.client.Do(req, &budget)
	if err != nil {
		return nil, resp, err
	}

	return budget, resp, nil
}

// DeleteOrganizationBudget deletes a budget of an organization.
//
// GitHub API docs: https://docs.github.com/rest/billing/budgets?apiVersion=2022-11-28#delete-a-budget-for-an-organization
//
//meta:operation DELETE /organizations/{org}/settings/billing/budgets/{budget_id}
func (s *BillingService) DeleteOrganizationBudget(ctx context.Context, org, budgetID string) (*OrganizationDeleteBudgetResponse, *Response, error) {
	u := fmt.Sprintf("organizations/%v/settings/billing/budgets/%v", org, budgetID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var deleted *OrganizationDeleteBudgetResponse
	resp, err := s.client.Do(req, &deleted)
	if err != nil {
		return nil, resp, err
	}

	return deleted, resp, nil
}
