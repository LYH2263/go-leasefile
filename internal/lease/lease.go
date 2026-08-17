package lease
import "time"
type Lease struct { Expires time.Time }
func (l Lease) Alive(now time.Time) bool { return now.Before(l.Expires) }
