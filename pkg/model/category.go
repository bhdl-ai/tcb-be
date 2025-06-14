package model

type Category struct {
	CategoryId   string
	Name         string
	Description  string
	UserPortrait string
}

func (Category) TableName() string {
	return "categories"
}
