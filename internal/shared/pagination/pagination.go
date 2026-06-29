package pagination

import (
	"math"

	"github.com/gofiber/fiber/v2"
)

// Params berisi parameter paginasi yang di-parse dari query string.
type Params struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

// Meta berisi metadata hasil paginasi untuk disertakan di response.
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Result adalah wrapper generik untuk data hasil query dengan paginasi.
type Result[T any] struct {
	Data []T
	Meta Meta
}

const (
	defaultPage    = 1
	defaultPerPage = 10
	maxPerPage     = 100
)

// ParseFromCtx mengambil parameter page dan per_page dari query string Fiber context.
func ParseFromCtx(c *fiber.Ctx) Params {
	page := c.QueryInt("page", defaultPage)
	perPage := c.QueryInt("per_page", defaultPerPage)

	if page < 1 {
		page = defaultPage
	}
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	return Params{Page: page, PerPage: perPage}
}

// Offset menghitung nilai OFFSET untuk query SQL berdasarkan page dan per_page.
func (p Params) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// BuildMeta membuat Meta dari parameter paginasi dan total record.
func BuildMeta(params Params, total int64) Meta {
	totalPages := int(math.Ceil(float64(total) / float64(params.PerPage)))
	if totalPages == 0 {
		totalPages = 1
	}
	return Meta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: totalPages,
	}
}
