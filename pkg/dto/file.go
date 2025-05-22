package dto

import "mime/multipart"

type File struct {
	DTO
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

type UploadFile struct {
	File        *multipart.FileHeader `form:"file" validate:"required"`
	Description string                `form:"description"`
}
