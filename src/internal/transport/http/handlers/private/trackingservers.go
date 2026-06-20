package private

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func (h *Handler) SelectTrackingServers(c *gin.Context) {
	servers := h.trackingservers.Enabled(c.Request.Context())
	options := make([]map[string]string, 0, len(servers))

	for _, ts := range servers {
		options = append(options, map[string]string{
			"text":  fmt.Sprintf("%s (%s:%d)", ts.Name, ts.Addr, ts.Port),
			"value": fmt.Sprintf("%s:%d", ts.Addr, ts.Port),
		})
	}

	c.JSON(200, gin.H{
		"data": options,
	})
}
