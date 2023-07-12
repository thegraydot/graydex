package graydex

import (
	"time"
)

type comic struct {
	id        int
	gcd_id    int
	barcode   int
	title     string
	year      string
	issue     string
	slabbed   int
	grade     string
	supplier  string
	cost      float64
	purchased time.Time
	tags      string
}
