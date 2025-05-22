package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type storageController struct {
	api.Controller
	storageService service.StorageService
}

func NewStorageController(di do.Injector) api.Controller {
	return &storageController{
		storageService: do.MustInvoke[service.StorageService](di),
	}
}

func (s *storageController) Register(g *echo.Group) {
	g = g.Group("/storage")
	g.POST("/file", s.Upload)
}

// Upload
//
//	@title		Upload API
//	@summary	Upload API
//	@id			upload-file
//	@tags		Storage
//	@accept		mpfd
//	@produce	json
//	@param		file		formData	file	true	"file"
//	@param		description	formData	string	false	"description"
//	@success	200			{object}	api.Response[dto.File]
//	@failure	400			{object}	api.Response[dto.File]
//	@router		/storage/file [post]
func (s *storageController) Upload(c echo.Context) error {
	return api.Execute(c, s.storageService.UploadFile)
}
