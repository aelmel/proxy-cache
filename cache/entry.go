package cache

import "time"

type entry struct {
	Data      []byte
	ExpiresAt time.Time
}
