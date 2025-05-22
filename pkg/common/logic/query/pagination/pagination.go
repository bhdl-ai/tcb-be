package pagination

import (
	"strings"

	"gorm.io/gorm"
)

const DefaultPage = 1
const DefaultPageLimit = 20

type order struct {
	Field string
	Order string
}

type Page struct {
	Page      int    `json:"page" query:"page"` // start from 1
	Limit     int    `json:"limit" query:"limit"`
	Order     string `json:"order" query:"order"`
	Total     int64  `json:"total"`
	TotalPage int64  `json:"total_page"`
	orders    []order
	corrected bool
}

func (p *Page) Correct() {
	if p.Page < 1 {
		p.Page = DefaultPage
	}
	if p.Limit < 1 {
		p.Limit = DefaultPageLimit
	}
	if p.Order != "" {
		orders := strings.Split(p.Order, ",")
		for _, o := range orders {
			if strings.HasPrefix(o, "-") {
				p.orders = append(p.orders, order{Field: strings.TrimPrefix(o, "-"), Order: "DESC"})
			} else {
				p.orders = append(p.orders, order{Field: o, Order: "ASC"})
			}
		}
	}
	p.corrected = true
}

func (p *Page) Offset() int {
	return (p.Page - 1) * p.Limit
}

func (p *Page) Apply(db *gorm.DB) *gorm.DB {
	if !p.corrected {
		p.Correct()
	}
	db = db.Limit(p.Limit).Offset(p.Offset())
	for _, o := range p.orders {
		db = db.Order(o.Field + " " + o.Order)
	}
	return db
}

func (p *Page) SetTotal(total int64) {
	p.Total = total
	p.TotalPage = total / int64(p.Limit)
	if total%int64(p.Limit) != 0 {
		p.TotalPage++
	}
}
