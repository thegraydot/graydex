package graydex

import (
	"time"
)

type comic struct {
	gcd_id    int
	barcode   int
	slabbed   int
	grade     string
	supplier  string
	cost      float64
	purchased time.Time
	tags      string
	notes     string
}
