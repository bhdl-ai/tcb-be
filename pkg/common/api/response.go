package api

import (
	"net/http"

	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Metadata struct {
	*pagination.Page
	Code    int    `json:"code"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

type IResponse interface {
	GetCode() int
}

type Response[T any] struct {
	Metadata Metadata `json:"metadata"`
	Data     *T       `json:"data,omitempty"`
}

func NewResponse[T any]() *Response[T] {
	return &Response[T]{
		Metadata: Metadata{},
	}
}

func (r *Response[T]) GetCode() int {
	return r.Metadata.Code
}

func (r *Response[T]) WithMessage(msg string) *Response[T] {
	r.Metadata.Message = msg
	return r
}

func (r *Response[T]) WithError(err string) *Response[T] {
	r.Metadata.Error = err
	return r
}

func (r *Response[T]) WithPagination(p *pagination.Page) *Response[T] {
	r.Metadata.Page = p
	return r
}

func (r *Response[T]) WithCode(code int) *Response[T] {
	r.Metadata.Code = code
	return r
}

func (r *Response[T]) WithData(data T) *Response[T] {
	r.Data = &data
	return r
}

func Success[T any](data T) *Response[T] {
	return NewResponse[T]().WithCode(http.StatusOK).WithData(data)
}

func Info(msg string) *Response[any] {
	return NewResponse[any]().WithCode(http.StatusOK).WithMessage(msg)
}

func BadRequest(err string) *Response[any] {
	return NewResponse[any]().WithCode(http.StatusBadRequest).WithError(err)
}

func NotFound(err string) *Response[any] {
	return NewResponse[any]().WithCode(http.StatusNotFound).WithError(err)
}

func InternalServerError(err string) *Response[any] {
	return NewResponse[any]().WithCode(http.StatusInternalServerError).WithError(err)
}

func FromError(err error) *Response[any] {
	if cErr, ok := err.(*errors.Error); ok {
		return NewResponse[any]().WithCode(cErr.Code).WithError(cErr.Message)
	}
	return InternalServerError(err.Error())
}
