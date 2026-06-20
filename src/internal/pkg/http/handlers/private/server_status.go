package private

import (
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/AsTR0I/xashloger-v2/internal/domain/trackingserver"
	"github.com/gin-gonic/gin"
)

func (h *Handler) ServerStatus(c *gin.Context) {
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

	if len(options) > 1 {
		sort.Slice(options, func(i, j int) bool {
			addrI, _ := options[i]["addr"].(string)
			addrJ, _ := options[j]["addr"].(string)

			ipI, portI := splitAddr(addrI)
			ipJ, portJ := splitAddr(addrJ)

			if ipI != ipJ {
				return ipI < ipJ
			}

			return portI < portJ
		})
	}

	c.JSON(200, gin.H{
		"data": options,
	})
}

func splitAddr(addr string) (string, int) {
	lastColon := strings.LastIndex(addr, ":")
	if lastColon == -1 {
		return addr, 0
	}

	ip := addr[:lastColon]
	portStr := addr[lastColon+1:]
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return ip, 0
	}

	return ip, port
}
