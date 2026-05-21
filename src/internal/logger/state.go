package logger

import (
	"os"
	"sync"
)

type handlerState struct {
	mu   sync.Mutex
	date string
	file *os.File
}
