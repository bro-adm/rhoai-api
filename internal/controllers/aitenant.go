package controllers

import "context"

const KeyAITenant = "ai_tenant"

type AITenantController struct{}

func NewAITenantController() *AITenantController {
	return &AITenantController{}
}

func (c *AITenantController) Key() string { return KeyAITenant }

func (c *AITenantController) List(ctx context.Context) ([]string, error) {
	return nil, nil
}
