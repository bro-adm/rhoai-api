package controllers

import "context"

const KeyOrganization = "organization"

type OrganizationController struct{}

func NewOrganizationController() *OrganizationController {
	return &OrganizationController{}
}

func (c *OrganizationController) Key() string { return KeyOrganization }

func (c *OrganizationController) List(ctx context.Context) ([]string, error) {
	return nil, nil
}
