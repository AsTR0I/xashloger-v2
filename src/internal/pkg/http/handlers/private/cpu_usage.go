package private

import (
	"github.com/AsTR0I/xashloger-v2/internal/domain/cpuusage"
	"github.com/gin-gonic/gin"
)

func (h *Handler) CpuUsage(c *gin.Context) {
	period := c.DefaultQuery("period", "today")

	var data []cpuusage.CpuUsageRecord

	switch period {
	case "today":
		data = h.cpuUsage.Today()

	case "yesterday":
		data = h.cpuUsage.Yesterday()

	case "week":
		data = h.cpuUsage.Week()

	default:
		c.JSON(400, gin.H{
			"error": "invalid period",
		})
		return
	}

	c.JSON(200, data)

}
