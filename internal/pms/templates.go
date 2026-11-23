package pms

const (
	DeptEngine = "engine"
	DeptDeck   = "deck"
)

// DefaultMonthlyTemplates dari form PMS BEST Voyager 5:
// - Engine: interval "Setiap Bulan"
// - Deck: interval "Setiap Bulan"
// Interval lain (harian/mingguan/jam) belum masuk MVP.
var DefaultMonthlyTemplates = []struct {
	Code       string
	Title      string
	Department string
	Order      int32
}{
	// —— Engine ——
	{Code: "eng_me_p_19", Department: DeptEngine, Order: 1, Title: "ME (P) — Sirip radiator (periksa dan bersihkan)"},
	{Code: "eng_me_p_20", Department: DeptEngine, Order: 2, Title: "ME (P) — Air cleaner element (bersihkan, periksa, ganti)"},
	{Code: "eng_me_p_21", Department: DeptEngine, Order: 3, Title: "ME (P) — Bersihkan bagian dalam pernapasan mesin"},
	{Code: "eng_me_p_22", Department: DeptEngine, Order: 4, Title: "ME (P) — Stop solenoid (periksa atau ganti)"},
	{Code: "eng_gb_p_2", Department: DeptEngine, Order: 5, Title: "Gear box (P) — Bearing & seal (periksa)"},
	{Code: "eng_gb_p_3", Department: DeptEngine, Order: 6, Title: "Gear box (P) — Mur dan baut pondasi (kencangkan ulang)"},
	{Code: "eng_me_s_19", Department: DeptEngine, Order: 7, Title: "ME (S) — Sirip radiator (periksa dan bersihkan)"},
	{Code: "eng_me_s_20", Department: DeptEngine, Order: 8, Title: "ME (S) — Air cleaner element (bersihkan, periksa, ganti)"},
	{Code: "eng_me_s_21", Department: DeptEngine, Order: 9, Title: "ME (S) — Bersihkan bagian dalam pernapasan mesin"},
	{Code: "eng_me_s_22", Department: DeptEngine, Order: 10, Title: "ME (S) — Stop solenoid (periksa atau ganti)"},
	{Code: "eng_gb_s_2", Department: DeptEngine, Order: 11, Title: "Gear box (S) — Bearing & seal (periksa)"},
	{Code: "eng_gb_s_3", Department: DeptEngine, Order: 12, Title: "Gear box (S) — Mur dan baut pondasi (kencangkan ulang)"},
	{Code: "eng_steer_2", Department: DeptEngine, Order: 13, Title: "Steering gear — Seal silinder hidraulik (periksa)"},
	{Code: "eng_steer_3", Department: DeptEngine, Order: 14, Title: "Steering gear — Solenoid atau motor listrik (periksa)"},
	{Code: "eng_gs_2", Department: DeptEngine, Order: 15, Title: "GS pump — Coupling / karet coupling (periksa)"},
	{Code: "eng_gs_3", Department: DeptEngine, Order: 16, Title: "GS pump — Bearing & mechanical seal (periksa)"},
	{Code: "eng_gs_4", Department: DeptEngine, Order: 17, Title: "GS pump — Impeller & shaft (periksa)"},
	{Code: "eng_ftp_2", Department: DeptEngine, Order: 18, Title: "Fuel transfer pump — Coupling / karet coupling (periksa)"},
	{Code: "eng_ftp_3", Department: DeptEngine, Order: 19, Title: "Fuel transfer pump — Bearing & mechanical seal (periksa)"},
	{Code: "eng_ftp_4", Department: DeptEngine, Order: 20, Title: "Fuel transfer pump — Impeller & shaft (periksa)"},
	{Code: "eng_fwp_2", Department: DeptEngine, Order: 21, Title: "Fresh water pump — Coupling / karet coupling (periksa)"},
	{Code: "eng_fwp_3", Department: DeptEngine, Order: 22, Title: "Fresh water pump — Bearing & mechanical seal (periksa)"},
	{Code: "eng_fwp_4", Department: DeptEngine, Order: 23, Title: "Fresh water pump — Impeller & shaft (periksa)"},
	{Code: "eng_puri_2", Department: DeptEngine, Order: 24, Title: "Purifier MDO — Bersihkan piringan"},
	{Code: "eng_puri_3", Department: DeptEngine, Order: 25, Title: "Purifier MDO — Bearing & mechanical seal (periksa)"},
	{Code: "eng_puri_4", Department: DeptEngine, Order: 26, Title: "Purifier MDO — Cek dan ganti oli"},
	{Code: "eng_ows_2", Department: DeptEngine, Order: 27, Title: "Oil water separator — OWS filter (periksa & bersihkan)"},
	{Code: "eng_ows_3", Department: DeptEngine, Order: 28, Title: "Oil water separator — Valve (periksa)"},
	{Code: "eng_tank_2", Department: DeptEngine, Order: 29, Title: "Tanki — Tanki bahan bakar harian (bersihkan)"},
	{Code: "eng_winch_2", Department: DeptEngine, Order: 30, Title: "Winch jangkar — Coupling / karet coupling (periksa)"},
	{Code: "eng_winch_3", Department: DeptEngine, Order: 31, Title: "Winch jangkar — Bearing & mechanical seal (periksa)"},
	{Code: "eng_winch_4", Department: DeptEngine, Order: 32, Title: "Winch jangkar — Ganti oli"},

	// —— Deck ——
	{Code: "deck_19", Department: DeptDeck, Order: 101, Title: "Manholes — Lumasi semua mur lubang"},
	{Code: "deck_20", Department: DeptDeck, Order: 102, Title: "Manholes — Lakukan pemeliharaan pada area berkarat dan dicat"},
	{Code: "deck_21", Department: DeptDeck, Order: 103, Title: "Manholes — Ganti gasket packing jika tidak lagi dapat digunakan"},
	{Code: "deck_22", Department: DeptDeck, Order: 104, Title: "Pipa udara — Lakukan pemeliharaan pada area berkarat dan dicat"},
	{Code: "deck_23", Department: DeptDeck, Order: 105, Title: "Pipa udara — Tandai semua pipa udara dan pipa air bersih"},
	{Code: "deck_31", Department: DeptDeck, Order: 106, Title: "Winch & anchor chain — Periksa rantai (keausan, baut longgar/hilang, deformasi)"},
	{Code: "deck_32", Department: DeptDeck, Order: 107, Title: "Winch & anchor chain — Periksa konektor kendor atau karat pada pin kunci taper"},
	{Code: "deck_33", Department: DeptDeck, Order: 108, Title: "Winch & anchor chain — Pastikan swivel (kili-kili) bergerak bebas"},
	{Code: "deck_34", Department: DeptDeck, Order: 109, Title: "Winch & anchor chain — Lakukan pemeliharaan pada area berkarat dan dicat"},
	{Code: "deck_35", Department: DeptDeck, Order: 110, Title: "Winch & anchor chain — Bilas dengan air bersih berkala / setelah dipakai"},
	{Code: "deck_36", Department: DeptDeck, Order: 111, Title: "Winch & anchor chain — Periksa rantai dan tautan penghubung setelah jangkar dipakai"},
	{Code: "deck_37", Department: DeptDeck, Order: 112, Title: "Second & towing rope — Simpan tali di palet kayu dan tutup terpal"},
	{Code: "deck_38", Department: DeptDeck, Order: 113, Title: "Second & towing rope — Perawatan tali jika ada cacat"},
	{Code: "deck_39", Department: DeptDeck, Order: 114, Title: "Second & towing rope — Oleskan pelumas pada pin shackle"},
	{Code: "deck_54", Department: DeptDeck, Order: 115, Title: "Toilet, shower & laundry — Lakukan pemeliharaan pada area berkarat dan dicat"},
	{Code: "deck_57", Department: DeptDeck, Order: 116, Title: "Ventilasi akomodasi — Lumasi mur, pegangan, dan engsel penutup ventilasi"},
	{Code: "deck_58", Department: DeptDeck, Order: 117, Title: "Ventilasi akomodasi — Tandai posisi buka/tutup pada pegangan ventilasi"},
	{Code: "deck_59", Department: DeptDeck, Order: 118, Title: "Ventilasi akomodasi — Lakukan pemeliharaan pada area berkarat dan dicat"},
	{Code: "deck_75", Department: DeptDeck, Order: 119, Title: "Navigation equipment — Intercom"},
	{Code: "deck_76", Department: DeptDeck, Order: 120, Title: "Navigation equipment — Vessel Tracking System"},
	{Code: "deck_77", Department: DeptDeck, Order: 121, Title: "Safety equipment — EPIRB"},
	{Code: "deck_78", Department: DeptDeck, Order: 122, Title: "Safety equipment — SART"},
	{Code: "deck_79", Department: DeptDeck, Order: 123, Title: "Safety equipment — Life Raft"},
	{Code: "deck_80", Department: DeptDeck, Order: 124, Title: "Safety equipment — Life Buoy"},
	{Code: "deck_81", Department: DeptDeck, Order: 125, Title: "Safety equipment — Life Jacket"},
	{Code: "deck_82", Department: DeptDeck, Order: 126, Title: "Safety equipment — APAR"},
	{Code: "deck_83", Department: DeptDeck, Order: 127, Title: "Safety equipment — MOB Signal"},
	{Code: "deck_84", Department: DeptDeck, Order: 128, Title: "Safety equipment — Line Throwing"},
}

func DepartmentLabel(dept string) string {
	switch dept {
	case DeptEngine:
		return "Engine"
	case DeptDeck:
		return "Deck"
	default:
		return dept
	}
}
