package rcon

import (
	"strconv"
	"strings"

	"github.com/AsTR0I/xashloger-v2/internal/domain/player"
)

func (s *Service) ParseRCONPlayers(out string) []player.RconPlayer {
	var players []player.RconPlayer

	lines := strings.Split(out, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "log ") ||
			strings.HasPrefix(line, "9No challenge") {
			continue
		}

		if strings.HasPrefix(line, "map:") || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		id := fields[0]
		frags := parseInt(fields[1])
		deaths := 0

		ip := fields[len(fields)-1]

		uaEnd := strings.Index(line, ")")
		if uaEnd == -1 {
			continue
		}

		name := strings.TrimSpace(line[uaEnd+1:])
		if strings.HasSuffix(name, ip) {
			name = strings.TrimSpace(strings.TrimSuffix(name, ip))
		}

		players = append(players, player.RconPlayer{
			ID:     id,
			Name:   name,
			IP:     ip,
			Frags:  frags,
			Deaths: deaths,
		})
	}

	return players
}

func parseInt(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}
