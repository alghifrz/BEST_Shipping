// Package seed holds PMS Engine template rows for demo seeding.
//
// TODO(Q-8, Q-15): this file contains BEST source task titles (not anonymized).
// NDA status with BEST is still unclear — do not copy these strings into docs,
// fixtures, or tests outside this seed package.
package seed

// Equipment type codes (match pms_equipment_types CHECK).
const (
	TypeMainEngine   = "MAIN_ENGINE"
	TypeGearBox      = "GEAR_BOX"
	TypeAuxEngine    = "AUX_ENGINE"
	TypeSteeringGear = "STEERING_GEAR"
	TypePump         = "PUMP"
	TypeOWS          = "OWS"
	TypeTank         = "TANK"
)

// Interval kinds.
const (
	KindDaily   = "DAILY"
	KindWeekly  = "WEEKLY"
	KindMonthly = "MONTHLY"
	KindMonths  = "MONTHS"
	KindHours   = "HOURS"
)

// Template is one Engine task template row.
type Template struct {
	EquipmentTypeCode string
	Title             string
	IntervalKind      string
	IntervalValue     *int // nil for DAILY/WEEKLY/MONTHLY
	SortOrder         int
	IsAdvisory        bool
}

func intPtr(v int) *int { return &v }

// EngineTemplates is the full Engine list (titles copied verbatim from source).
var EngineTemplates = []Template{
	// —— MAIN_ENGINE ——
	{TypeMainEngine, "Sirip Radiator (Periksa dan Bersihkan) Radiator Fins (Check and Clean)", KindMonthly, nil, 1, false},
	{TypeMainEngine, "Air Cleaner Element (Bersihkan, Periksa, dan Ganti) Air Cleaner Element (Clean, Check, and Replace)", KindMonthly, nil, 2, false},
	{TypeMainEngine, "Membersihkan Bagian Dalam Pernafasan Mesin Cleaning the Inside of the Engine Breathers", KindMonthly, nil, 3, false},
	{TypeMainEngine, "Stop Solenoid (Periksa atau Ganti) Stop Solenoid (Inspect or Replace)", KindMonthly, nil, 4, false},

	{TypeMainEngine, "Valve Clearance (Periksa kebocoran dan Sesuaikan) Periksa mekanisme katup pada saat yang sama.", KindHours, intPtr(1000), 10, false},
	{TypeMainEngine, "Fuel Injection Timing (Periksa dan Sesuaikan) Fuel Injection Timing (Inspect and Adjust)", KindHours, intPtr(1000), 11, false},
	{TypeMainEngine, "Nozzle Injeksi Bahan Bakar (Ganti Ujung Nozzle) Periksa kondisi semprotan dan sesuaikan tekanan injeksi bahan bakar setelah penggantian", KindHours, intPtr(1000), 12, false},
	{TypeMainEngine, "Memeriksa Gerakan Rak (Selama Operasi) dari Pompa Injeksi Bahan Bakar (Termasuk Gubervernor) Checking Movement of the Rack (During Operation) of the Fuel Injection Pump (Including the Governor)", KindHours, intPtr(1000), 13, false},
	{TypeMainEngine, "Injector (Lakukan pengetestan injector) Tester injector", KindHours, intPtr(1000), 14, false},
	{TypeMainEngine, "Pipa Bahan Bakar (Periksa) Fuel Pipe (Inspect)", KindHours, intPtr(1000), 15, false},
	{TypeMainEngine, "Pipa Oli (Periksa) Oil Pipe (Inspect)", KindHours, intPtr(1000), 16, false},
	{TypeMainEngine, "Turbocharger (Periksa dan bersihkan) Turbocharger (Inspect)", KindHours, intPtr(1000), 17, false},
	{TypeMainEngine, "Peredam (Periksa) Damper (Inspect)", KindHours, intPtr(1000), 18, false},
	{TypeMainEngine, "Stater (Periksa) Stater (Inspect)", KindHours, intPtr(1000), 19, false},
	{TypeMainEngine, "Protection Devices Operation (Periksa) Protection Devices Operation (Inspect)", KindHours, intPtr(1000), 20, false},

	{TypeMainEngine, "Disarankan untuk memeriksa karakteristik oli mesin pada saat yang sama. Filter oli harus diganti ketika lampu alarm filter menyala.", KindHours, intPtr(750), 30, false},
	{TypeMainEngine, "Filter Bahan Bakar (Ganti) Fuel Filter (Replace)", KindHours, intPtr(750), 31, false},

	{TypeMainEngine, "Filter Kasa (Bersihkan) Gauze Filter (Clean)", KindHours, intPtr(500), 40, false},

	{TypeMainEngine, "Sabuk dan Ketegangan Sabuk (Periksa dan Sesuaikan) Belt and Belt Tensin (Inspect and Adjust)", KindWeekly, nil, 50, false},
	{TypeMainEngine, "Sistem Bahan Bakar (Keluarkan Udara) Fuel System (Bleed Air)", KindWeekly, nil, 51, false},

	{TypeMainEngine, "Tangki Bahan Bakar (Buang Air) Fuel Tank (Drain Water)", KindDaily, nil, 60, false},
	{TypeMainEngine, "Intercooler (Cek kondisi saat engine nyala & mati) Intercooler (check condition engine on & off)", KindDaily, nil, 61, false},

	// —— GEAR_BOX ——
	{TypeGearBox, "Bearing & Seal (Periksa) Bearing & Seal (Check)", KindMonthly, nil, 1, false},
	{TypeGearBox, "Mur dan Baut Pondasi (Check dan Kencangkan Ulang) Foundation Bolt and Nut (Check and Retighten)", KindMonthly, nil, 2, false},
	{TypeGearBox, "Filter Oli (Ganti) Lubricant Oil Filter (Replace)", KindHours, intPtr(1600), 10, false},
	{TypeGearBox, "Oli Gear Box (Ganti) Lubricant Oil Gear Box (Replace)", KindHours, intPtr(1600), 11, false},
	{TypeGearBox, "Pemeriksaan Visual Secara Keseluruhan Overall Visual Gear Box", KindDaily, nil, 20, false},

	// —— AUX_ENGINE ——
	{TypeAuxEngine, "Selang Sistem Bahan Bakar & Sistem Pendingin (Ganti) Fuel System & Cooling System Hoses (Replace)", KindMonths, intPtr(2), 1, false},

	{TypeAuxEngine, "Kuras, Siram, dan Isi Ulang Sistem Pendingin Dengan Pendingin Baru Drain, Flush and Refill Cooling System With New Coolant", KindHours, intPtr(1000), 10, false},
	{TypeAuxEngine, "Intake / Exhaust Valve Clearance (Sesuaikan) Intake / Exhaust Valve Clearance (Adjust)", KindHours, intPtr(1000), 11, false},
	{TypeAuxEngine, "Fuel Injectors (Periksa, Bersihkan & Uji) Fuel Injectors (Inspect, Clean & Test)", KindHours, intPtr(1000), 12, false},
	{TypeAuxEngine, "Periksa Turbocharger Cuci Blower Jika Diperlukan Inspect Turbocharger Blower Wash As Necessary", KindHours, intPtr(1000), 13, false},
	{TypeAuxEngine, "Sistem Pernafasan Bak Mesin (Periksa) Crankcase Breather System (Inspect)", KindHours, intPtr(1000), 14, false},
	{TypeAuxEngine, "Lap Intake / Exhaust Valve Seats Lap Intake / Exhaust Valve Seats", KindHours, intPtr(1000), 15, false},

	{TypeAuxEngine, "Filter Bahan Bakar (Ganti) Engine Oil Filter (Replace)", KindHours, intPtr(500), 20, false},
	{TypeAuxEngine, "Elemen Pembersih Udara (Bersihkan atau Ganti) Air Cleaner Elemen (Cleaning or Replace)", KindHours, intPtr(500), 21, false},

	{TypeAuxEngine, "Tuas Pengatur & Kontrol Kecepatan Mesin (Periksa & Sesuaikan Governor Lever & Engine Speed Control (Check & Adjust)", KindHours, intPtr(250), 30, false},
	{TypeAuxEngine, "Oli Mesin (Kuras & Isi) Engine Oil (Drain & Fill)", KindHours, intPtr(250), 31, false},
	{TypeAuxEngine, "Filter Oli Mesin (Ganti) Engine Oil Filter (Replace)", KindHours, intPtr(250), 32, false},
	{TypeAuxEngine, "Baterai (Periksa) Battery (Check)", KindHours, intPtr(250), 33, false},
	{TypeAuxEngine, "Sirip Radiator (Periksa & Bersihkan) Radiator Fins (Check & Clean)", KindHours, intPtr(250), 34, false},
	{TypeAuxEngine, "Cooling Fan V-Belt (Periksa & Sesuaikan) Cooling Fan V-Belt (Check & Adjust)", KindHours, intPtr(250), 35, false},

	{TypeAuxEngine, "Pemeriksaan Visual Secara Keseluruhan Overall Visual Check", KindDaily, nil, 40, false},
	{TypeAuxEngine, "Pendingin Mesin (Periksa & Isi Ulang) Engine Coolat (Check & Refill)", KindDaily, nil, 41, false},
	{TypeAuxEngine, "Tingkat Oli Mesin (Periksa) Engine Oil Level (Check)", KindDaily, nil, 42, false},
	{TypeAuxEngine, "Indikator Peralatan Listrik (Periksa) Alternator/Dinamo Stater Indicators Electrical Equipment (Check)", KindDaily, nil, 43, false},

	// —— STEERING_GEAR ——
	{TypeSteeringGear, "Seal Silinder Hidraulik (Periksa) Hydraulic Cylinder Seal (Check)", KindMonthly, nil, 1, false},
	{TypeSteeringGear, "Selenoid atau Motor Listrik (Periksa) Selenoid or Electro Motor (Check)", KindMonthly, nil, 2, false},
	{TypeSteeringGear, "Pompa Hidraulik (Periksa) Hydraulic Pump (Check)", KindWeekly, nil, 10, false},
	{TypeSteeringGear, "Pemeriksaan Visual Secara Keseluruhan Overall Visual (Check)", KindDaily, nil, 20, false},
	{TypeSteeringGear, "Tingkat Oli (Periksa & Isi Ulang) Level Oli (Check & Refill)", KindDaily, nil, 21, false},

	// —— PUMP (GS / Fuel Transfer / Fresh Transfer / Purifier MDO / Winch Jangkar) ——
	{TypePump, "Coupling/Karet Coupling (Periksa) Coupling/Karet Coupling (Check)", KindMonthly, nil, 1, false},
	{TypePump, "Bearing & Mechanical Seal (Periksa) Bearing & Mechanical Seal (Check)", KindMonthly, nil, 2, false},
	{TypePump, "Impeller & Shaft (Periksa) Impeller & Shaft (Check)", KindMonthly, nil, 3, false},
	{TypePump, "Pemeriksaan Visual Secara Keseluruhan Overall Visual Pump", KindDaily, nil, 10, false},

	// —— OWS ——
	{TypeOWS, "OWS Filter (Periksa & Bersihkan) OWS Filter (Check & Clean)", KindMonthly, nil, 1, false},
	{TypeOWS, "Valve (Periksa) Valve (Check)", KindMonthly, nil, 2, false},
	{TypeOWS, "15 PPM Alarm (Periksa) 15 PPM Alarm (Check)", KindWeekly, nil, 10, false},

	// —— TANK ——
	{TypeTank, "Tanki Air Tawar (Cek & Bersihkan) Fresh Water Tank (Clean)", KindMonths, intPtr(2), 1, false},
	{TypeTank, "Tanki Ballast (Cek & Bersihkan) Ballast Tank (Clean)", KindMonths, intPtr(2), 2, false},
	{TypeTank, "Tanki Bahan Bakar Double Bottom (Bersihkan) Double Bottom Tank Fuel Oil (Clean)", KindMonths, intPtr(2), 3, false},
	{TypeTank, "Tanki Bahan Bakar Harian (Bersihkan) Daily Tank Fuel Oil (Clean)", KindMonthly, nil, 10, false},
}

// EquipmentTypeNames maps code → display name.
var EquipmentTypeNames = map[string]string{
	TypeMainEngine:   "Main Engine",
	TypeGearBox:      "Gear Box",
	TypeAuxEngine:    "Aux Engine",
	TypeSteeringGear: "Steering Gear",
	TypePump:         "Pump",
	TypeOWS:          "Oil Water Separator",
	TypeTank:         "Tanki",
}

// ExpectedTaskCounts is non-advisory active template counts per type (for tests).
var ExpectedTaskCounts = map[string]int{
	TypeMainEngine:   22,
	TypeGearBox:      5,
	TypeAuxEngine:    19,
	TypeSteeringGear: 5,
	TypePump:         4,
	TypeOWS:          3,
	TypeTank:         4,
}

// ExpectedAdvisoryCounts per type.
var ExpectedAdvisoryCounts = map[string]int{}
