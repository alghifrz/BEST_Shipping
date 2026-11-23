package dailyreport

// ChecklistItemDef is one fixed item from the BEST daily PM check form.
type ChecklistItemDef struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Order int    `json:"order"`
}

// ChecklistItems mirrors "LAPORAN CEK HARIAN PREVENTIVE MAINTENANCE" (10 bagian).
var ChecklistItems = []ChecklistItemDef{
	{Code: "bbm", Label: "Cek BBM (tanki, hose, pipa)", Order: 1},
	{Code: "oli", Label: "Cek oli (ME, AE, gearbox & powerpack)", Order: 2},
	{Code: "air_pendingin", Label: "Cek air pendingin (ME & AE)", Order: 3},
	{Code: "valve", Label: "Cek kondisi valve/kran (seachest, ME, AE, BBM)", Order: 4},
	{Code: "baterai", Label: "Cek kondisi baterai/aki", Order: 5},
	{Code: "mesin_running", Label: "Cek kondisi mesin saat hidup/running", Order: 6},
	{Code: "panel", Label: "Cek indikator panel mesin (tekanan oli, gearbox, suhu & tekanan udara)", Order: 7},
	{Code: "kemudi", Label: "Cek fungsi sistem kemudi", Order: 8},
	{Code: "kelistrikan", Label: "Cek kelistrikan", Order: 9},
	{Code: "pump_purifier", Label: "Cek pump purifier", Order: 10},
}

