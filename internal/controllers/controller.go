package controllers

import "context"

type DomainController interface {
	Key() string
	List(ctx context.Context) ([]string, error)
}
