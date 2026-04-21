package compliance

import (
	"fmt"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
)

// StateRules is a per-state overlay on top of the federal floor.
type StateRules struct {
	State              string
	AllowsSundaySale   bool
	AllowsShipSpirits  bool
	RestrictedZipCodes map[string]bool
}

// Default rules (conservative). Customers in states not listed fall
// back to the federal floor only.
var stateDefaults = map[string]StateRules{
	"CA": {State: "CA", AllowsSundaySale: true, AllowsShipSpirits: true},
	"NY": {State: "NY", AllowsSundaySale: true, AllowsShipSpirits: true},
	"TX": {State: "TX", AllowsSundaySale: false, AllowsShipSpirits: true},
	"UT": {State: "UT", AllowsSundaySale: false, AllowsShipSpirits: false},
	"MN": {State: "MN", AllowsSundaySale: true, AllowsShipSpirits: true},
}

// ForState returns the rules for the given two-letter state code.
// Unknown states return the conservative default (no Sunday, no ship).
func ForState(state string) StateRules {
	if r, ok := stateDefaults[state]; ok {
		return r
	}
	return StateRules{State: state, AllowsSundaySale: false, AllowsShipSpirits: false}
}

// Jurisdiction ties state rules to time / product context.
type Jurisdiction struct {
	rules StateRules
}

// NewJurisdiction constructs a jurisdiction evaluator for a state.
func NewJurisdiction(state string) *Jurisdiction {
	return &Jurisdiction{rules: ForState(state)}
}

// CheckOrderAllowed returns nil when the given order context is allowed
// in the user's jurisdiction, or ErrJurisdictionBlocked otherwise.
func (j *Jurisdiction) CheckOrderAllowed(at time.Time, zipCode, productCategory string) error {
	if at.Weekday() == time.Sunday && !j.rules.AllowsSundaySale {
		return fmt.Errorf("CheckOrderAllowed: %w (no Sunday sale in %s)", errs.ErrJurisdictionBlocked, j.rules.State)
	}
	if productCategory == "spirits" && !j.rules.AllowsShipSpirits {
		return fmt.Errorf("CheckOrderAllowed: %w (no spirits shipment in %s)", errs.ErrJurisdictionBlocked, j.rules.State)
	}
	if j.rules.RestrictedZipCodes[zipCode] {
		return fmt.Errorf("CheckOrderAllowed: %w (restricted zip %s)", errs.ErrJurisdictionBlocked, zipCode)
	}
	return nil
}

// State returns the underlying state code.
func (j *Jurisdiction) State() string { return j.rules.State }
