package pms

import (
	"context"
	"time"
)

// RH equipment kinds understood by CurrentRHReader (maps to Daily Report columns).
const (
	RHKindMainEngine = "MAIN_ENGINE"
	RHKindAuxEngine  = "AUX_ENGINE"
)

// VesselRHDaySnapshot is one day of RH values from Daily Report (MVP columns).
type VesselRHDaySnapshot struct {
	Date  string
	RhMeP *string
	RhMeS *string
	RhAe1 *string
	RhAe2 *string
	RhAe3 *string
}

// CurrentRHReader reads the latest RH for a vessel equipment slot from Daily Report.
// Implemented by the dailyreport module — pms must not query daily_reports directly.
type CurrentRHReader interface {
	// CurrentRH returns the latest non-null RH for the given kind+position, or nil if missing.
	// kind: MAIN_ENGINE | AUX_ENGINE
	// position: PORT | STARBOARD | NO_1 | NO_2 | NO_3
	CurrentRH(ctx context.Context, vesselID, kind, position string) (*float64, error)
}

// VesselRHInRangeReader lists RH per day for admin PMS tracking matrix.
type VesselRHInRangeReader interface {
	ListVesselRHInRange(ctx context.Context, vesselID string, from, to time.Time) ([]VesselRHDaySnapshot, error)
}
