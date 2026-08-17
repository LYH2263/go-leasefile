package lease_test
import ("testing"; "time"; "github.com/LYH2263/go-leasefile/internal/lease")
func TestExpireAtBoundary(t *testing.T) {
	exp := time.Unix(100, 0)
	l := lease.Lease{Expires: exp}
	if l.Alive(exp) { t.Fatal("should expire at boundary") }
}
