package requestid

import "github.com/google/uuid"

func Generate() string {
	return uuid.NewString()
}
