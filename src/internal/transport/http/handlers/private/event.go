package private

import (
	"strconv"

	"github.com/AsTR0I/xashloger-v2/internal/transport/http/response"
	"github.com/gin-gonic/gin"
)

func (h *Handler) ListEvents(c *gin.Context) {
	limit := 50
	page := 1

	if v := c.Query("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if v := c.Query("page"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			page = parsed
		}
	}

	var searchFilter string
	if v := c.Query("search"); v != "" {
		searchFilter = v
	}

	var serverFilter string
	if v := c.Query("server"); v != "" {
		serverFilter = v
	}

	var typeFilter string
	if v := c.Query("type"); v != "" {
		typeFilter = v
	}

	offset := (page - 1) * limit

	events, total, err := h.query.ListEvents(
		c.Request.Context(),
		limit,
		offset,
		searchFilter,
		serverFilter,
		typeFilter,
	)
	if err != nil {
		response.Fail(c, 500, "internal error", "INTERNAL_ERROR")
		return
	}

	lastPage := int((total + int64(limit) - 1) / int64(limit))

	from := 0
	to := 0

	if total > 0 {
		from = offset + 1
		to = offset + len(events)

		if int64(to) > total {
			to = int(total)
		}
	}

	response.OK(c, events, response.PaginationMeta{
		Limit:       limit,
		Page:        page,
		Count:       int64(len(events)),
		Total:       total,
		CurrentPage: page,
		From:        from,
		To:          to,
		LastPage:    lastPage,
		PerPage:     limit,
	})
}
