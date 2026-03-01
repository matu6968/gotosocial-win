//go:build windows

package disk

import (
	"time"
)

func modtime(sys Stat_t) time.Time {
	return time.Unix(sys.Mtim.Sec, sys.Mtim.Nsec)
}
