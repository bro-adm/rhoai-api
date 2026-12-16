package parsers

import (
	"maps"
	"slices"
)

type ParsedQuery[T Term] struct {
	terms map[string][]T
}

type QueryParser[T Term] interface {
	Parse(query string) (*ParsedQuery[T], error)
}

func NewParsedQuery[T Term]() *ParsedQuery[T] {
	return &ParsedQuery[T]{terms: map[string][]T{}}
}

func (pq *ParsedQuery[T]) AddTerm(label string, term T) {
	pq.terms[label] = append(pq.terms[label], term)
}

func (pq *ParsedQuery[T]) Keys() []string {
	return slices.Sorted(maps.Keys(pq.terms))
}

func (pq *ParsedQuery[T]) Terms(label string) []T {
	return pq.terms[label]
}
