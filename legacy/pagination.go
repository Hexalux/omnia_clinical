package legacy

import (
	"net/url"
	"strconv"
)

const (
	DefaultPerPage = 25
	MaxPerPage     = 100
)

type PageParams struct {
	Page    int
	PerPage int
	Offset  int
}

type PageMeta struct {
	Page     int `json:"page"`
	PerPage  int `json:"per_page"`
	Total    int `json:"total"`
	LastPage int `json:"last_page"`
}

func ParsePageParams(q url.Values) PageParams {
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage <= 0 {
		perPage, _ = strconv.Atoi(q.Get("limit"))
	}
	if perPage <= 0 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}
	return PageParams{
		Page:    page,
		PerPage: perPage,
		Offset:  (page - 1) * perPage,
	}
}

func BuildPageMeta(p PageParams, total int) PageMeta {
	last := 1
	if total > 0 {
		last = (total + p.PerPage - 1) / p.PerPage
	}
	return PageMeta{
		Page:     p.Page,
		PerPage:  p.PerPage,
		Total:    total,
		LastPage: last,
	}
}
