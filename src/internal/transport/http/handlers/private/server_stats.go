package private

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
	"github.com/gin-gonic/gin"
)

func (h *Handler) ServersStatus(c *gin.Context) {
	ctx := c.Request.Context()

	servers := h.trackingservers.Enabled(ctx)

	var wg sync.WaitGroup
	var mu sync.Mutex

	options := make([]map[string]any, 0, len(servers))

	for _, ts := range servers {
		wg.Add(1)

		go func(ts trackingserver.TrackingServer) {
			defer wg.Done()

			addr := fmt.Sprintf("%s:%d", ts.Addr, ts.Port)
			out, err := h.rcon.Status(ctx, addr, ts.Password)
			if err != nil {
				h.logger.Error("rcon status failed",
					slog.String("server", addr),
					slog.String("err", err.Error()),
				)
				return
			}

			players := h.rcon.ParseRCONPlayers(out)

			mu.Lock()
			options = append(options, map[string]any{
				"server":  ts.Name,
				"addr":    addr,
				"players": players,
			})
			mu.Unlock()

		}(ts)
	}

	wg.Wait()

	if options == nil {
		options = make([]map[string]any, 0)
	}

	c.JSON(200, gin.H{
		"data": options,
	})
}
