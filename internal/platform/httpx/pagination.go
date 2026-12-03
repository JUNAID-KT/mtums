package httpx

import (
	"net/http"
	"strconv"

	"github.com/JUNAID-KT/mtums/internal/platform/apperror"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Page holds offset pagination parameters parsed from ?page=&page_size=.
type Page struct {
	Page     int
	PageSize int
}

// Offset returns the SQL OFFSET for the page.
func (p Page) Offset() int { return (p.Page - 1) * p.PageSize }

// Limit returns the SQL LIMIT for the page.
func (p Page) Limit() int { return p.PageSize }

// ParsePage reads page and page_size query parameters with defaults and bounds.
func ParsePage(r *http.Request) (Page, error) {
	p := Page{Page: 1, PageSize: DefaultPageSize}
	q := r.URL.Query()
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return p, apperror.Validation("invalid pagination", map[string]string{"page": "must be a positive integer"})
		}
		p.Page = n
	}
	if v := q.Get("page_size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > MaxPageSize {
			return p, apperror.Validation("invalid pagination", map[string]string{"page_size": "must be between 1 and 100"})
		}
		p.PageSize = n
	}
	return p, nil
}

// PageMeta describes the pagination state of a list response.
type PageMeta struct {
	Page       int `json:"page" example:"1"`
	PageSize   int `json:"page_size" example:"20"`
	Total      int `json:"total" example:"42"`
	TotalPages int `json:"total_pages" example:"3"`
}

// ListResponse is the generic envelope for paginated lists.
type ListResponse[T any] struct {
	Data []T      `json:"data"`
	Meta PageMeta `json:"meta"`
}

// NewList builds a ListResponse, never returning a nil data slice.
func NewList[T any](items []T, p Page, total int) ListResponse[T] {
	if items == nil {
		items = []T{}
	}
	pages := 0
	if p.PageSize > 0 {
		pages = (total + p.PageSize - 1) / p.PageSize
	}
	return ListResponse[T]{
		Data: items,
		Meta: PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total, TotalPages: pages},
	}
}
