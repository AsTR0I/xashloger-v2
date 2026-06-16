package port

import (
	"context"

	"github.com/AsTR0I/xashloger-v2/internal/domain/hldslog"
)

type LogStore interface {
	Save(
		ctx context.Context,
		log *hldslog.Log,
	) error
}
