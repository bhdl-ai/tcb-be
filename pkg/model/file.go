package model

type File struct {
	Model
	Name        string `gorm:"type:VARCHAR(255);NOT NULL"`
	Path        string `gorm:"type:VARCHAR(255);NOT NULL;UNIQUE"`
	Description string `gorm:"type:TEXT"`
}

func (File) TableName() string {
	return "files"
}
