package compliance

import (
	"fmt"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
)

// MinPurchaseAge is the regulatory floor for alcohol purchase in the US.
// See compliance/state-regulations.pdf — this is the federal threshold
// under the National Minimum Drinking Age Act (1984). It is NOT a product
// setting; do not change without legal sign-off.
const MinPurchaseAge = 21

// AgeGate enforces the regulatory floor. Stateless; safe to share
// across goroutines.
type AgeGate struct {
	nowFn func() time.Time
}

// NewAgeGate returns a gate using `nowFn` for current-time evaluation.
// Pass nil to default to time.Now.
func NewAgeGate(nowFn func() time.Time) *AgeGate {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &AgeGate{nowFn: nowFn}
}

// Check returns nil when the user meets the regulatory minimum, or
// ErrAgeGate otherwise. DOB is treated as a UTC day-precision value.
func (g *AgeGate) Check(dob time.Time) error {
	if dob.IsZero() {
		return fmt.Errorf("Check: %w (dob zero)", errs.ErrAgeGate)
	}
	age := YearsBetween(dob, g.nowFn())
	if age < MinPurchaseAge {
		return fmt.Errorf("Check: %w (age %d < %d)", errs.ErrAgeGate, age, MinPurchaseAge)
	}
	return nil
}

// IsNearBirthdayBoundary returns true when the user is within 365 days
// of turning MinPurchaseAge. Per regulation, online sellers must
// re-verify age at the point of each order if the DOB is within this
// boundary.
func (g *AgeGate) IsNearBirthdayBoundary(dob time.Time) bool {
	if dob.IsZero() {
		return false
	}
	target := dob.AddDate(MinPurchaseAge, 0, 0)
	now := g.nowFn()
	diff := now.Sub(target)
	// Within 365 days on either side of the 21st birthday.
	absDays := diff / (24 * time.Hour)
	if absDays < 0 {
		absDays = -absDays
	}
	return absDays <= 365
}

// YearsBetween returns the integer age in years between `from` and `to`
// (calendar-precision, not decimal years).
func YearsBetween(from, to time.Time) int {
	years := to.Year() - from.Year()
	if to.YearDay() < from.YearDay() {
		years--
	}
	return years
}
