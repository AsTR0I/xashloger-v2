package private

import (
	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v4/mem"
)

func (h *Handler) MemoryUsage(c *gin.Context) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"total":   vm.Total,
		"used":    vm.Used,
		"free":    vm.Available,
		"used_mb": vm.Used / 1024 / 1024,
		"free_mb": vm.Available / 1024 / 1024,
		"percent": vm.UsedPercent,
	})
}
