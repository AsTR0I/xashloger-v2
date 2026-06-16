package response

import "github.com/gin-gonic/gin"

type Response struct {
	Data  interface{} `json:"data"`
	Meta  interface{} `json:"meta,omitempty"`
	Error *Error      `json:"error,omitempty"`
}

type Error struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func OK(c *gin.Context, data any, meta any) {
	c.JSON(200, Response{
		Data: data,
		Meta: meta,
	})
}

func Fail(c *gin.Context, status int, msg string, code string) {
	c.JSON(status, Response{
		Error: &Error{
			Message: msg,
			Code:    code,
		},
	})
}

type PaginationMeta struct {
	Limit       int   `json:"limit"`
	Page        int   `json:"page"`
	Count       int64 `json:"count"`
	Total       int64 `json:"total"`
	CurrentPage int   `json:"current_page"`
	From        int   `json:"from"`
	To          int   `json:"to"`
	LastPage    int   `json:"last_page"`
	PerPage     int   `json:"per_page"`
}
