package rcon

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

type UDPClient struct {
	timeout time.Duration
}

func NewUDPClient(timeout time.Duration) *UDPClient {
	return &UDPClient{timeout: timeout}
}

func (c *UDPClient) Exec(
	ctx context.Context,
	addr string,
	password string,
	cmd string,
) (string, error) {

	fmt.Printf(
		"addr=%s password='%s' cmd='%s'\n",
		addr,
		password,
		cmd,
	)

	conn, err := net.DialTimeout("udp", addr, c.timeout)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(c.timeout))

	payload := fmt.Sprintf("\xff\xff\xff\xffrcon %s %s\n", password, cmd)
	if _, err := conn.Write([]byte(payload)); err != nil {
		return "", err
	}

	var out bytes.Buffer
	buf := make([]byte, 1024)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			break
		}

		if n > 4 {
			chunk := strings.TrimSpace(string(buf[4:n]))
			if chunk != "" && chunk != "print" {
				out.WriteString(chunk)
				out.WriteByte('\n')
			}
		}
	}

	return strings.TrimSpace(out.String()), nil
}
