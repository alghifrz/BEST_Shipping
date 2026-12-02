package pms

type PMSTrackingRHDayValue struct {
	Date  string  `json:"date"`
	Value *string `json:"value,omitempty"`
}

type PMSTrackingRHRowDTO struct {
	Label string                  `json:"label"`
	Key   string                  `json:"key"`
	Days  []PMSTrackingRHDayValue `json:"days"`
}

type rhMachineSpec struct {
	key   string
	label string
	pick  func(VesselRHDaySnapshot) *string
}

var trackingRHMachines = []rhMachineSpec{
	{key: "rh_me_p", label: "M/E (P)", pick: func(s VesselRHDaySnapshot) *string { return s.RhMeP }},
	{key: "rh_me_s", label: "M/E (S)", pick: func(s VesselRHDaySnapshot) *string { return s.RhMeS }},
	{key: "rh_ae_1", label: "A/E (No.1)", pick: func(s VesselRHDaySnapshot) *string { return s.RhAe1 }},
	{key: "rh_ae_2", label: "A/E (No.2)", pick: func(s VesselRHDaySnapshot) *string { return s.RhAe2 }},
	{key: "rh_ae_3", label: "A/E (No.3)", pick: func(s VesselRHDaySnapshot) *string { return s.RhAe3 }},
}

func buildRHTrackingRows(columnDays []string, snapshots []VesselRHDaySnapshot) []PMSTrackingRHRowDTO {
	byDate := make(map[string]VesselRHDaySnapshot, len(snapshots))
	for _, snap := range snapshots {
		byDate[snap.Date] = snap
	}
	out := make([]PMSTrackingRHRowDTO, 0, len(trackingRHMachines))
	for _, machine := range trackingRHMachines {
		row := PMSTrackingRHRowDTO{
			Label: machine.label,
			Key:   machine.key,
			Days:  make([]PMSTrackingRHDayValue, 0, len(columnDays)),
		}
		for _, day := range columnDays {
			snap, ok := byDate[day]
			var val *string
			if ok {
				val = machine.pick(snap)
			}
			row.Days = append(row.Days, PMSTrackingRHDayValue{Date: day, Value: val})
		}
		out = append(out, row)
	}
	return out
}
