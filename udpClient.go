package main

import (
	"fmt"
	"math/rand"
	"net"
	"time"
)

var players = []string{
	"Claude",
	"^1h^4sn",
	"^5= = = ^1D A Y I ^5 = = =",
	"PlayerOne",
	"Bot_Alex",
}

var weapons = []string{
	"ak47",
	"m4a1",
	"gluon gun",
	"knife",
	"awp",
}

var events = []string{
	"killed",
	"connected",
	"disconnected",
	"say",
	"suicide",
}

func main() {
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:20016")
	if err != nil {
		panic(err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < 10; i++ {
		msg := generateEvent()
		_, err := conn.Write([]byte(msg))
		if err != nil {
			panic(err)
		}

		if i%1000 == 0 {
			fmt.Println("sent:", i)
		}

		time.Sleep(time.Microsecond * 200)
	}
}

func generateEvent() string {
	ts := time.Now().UTC().Format("01/02/2006 - 15:04:05")

	player := randomPlayer()
	steamID := fmt.Sprintf("ID_%s", randString(8))
	playerID := rand.Intn(10000)

	event := events[rand.Intn(len(events))]

	switch event {

	case "killed":
		target := randomPlayer()
		weapon := weapons[rand.Intn(len(weapons))]

		return fmt.Sprintf(
			`L %s: "%s<%d><%s><CT>" killed "%s<%d><%s><TERRORIST>" with "%s"`,
			ts,
			player, playerID, steamID,
			target, rand.Intn(10000), steamID,
			weapon,
		)

	case "connected":
		ip := fmt.Sprintf("127.0.0.%d", rand.Intn(255))

		return fmt.Sprintf(
			`L %s: "%s<%d><%s><>" connected, address "%s:%d"`,
			ts,
			player, playerID, steamID,
			ip, 27015,
		)

	case "disconnected":
		return fmt.Sprintf(
			`L %s: "%s<%d><%s><>" disconnected`,
			ts,
			player, playerID, steamID,
		)

	case "say":
		msg := []string{"hello", "gg", "nice shot", "rush b", "lol"}[rand.Intn(5)]

		return fmt.Sprintf(
			`L %s: "%s<%d><%s><TERRORIST>" say "%s"`,
			ts,
			player, playerID, steamID,
			msg,
		)

	case "suicide":
		return fmt.Sprintf(
			`L %s: "%s<%d><%s><CT>" committed suicide with "%s"`,
			ts,
			player, playerID, steamID,
			weapons[rand.Intn(len(weapons))],
		)
	}

	return ""
}

func randomPlayer() string {
	return players[rand.Intn(len(players))]
}

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
