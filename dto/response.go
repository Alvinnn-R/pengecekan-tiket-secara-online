package dto

// Response untuk hasil pengecekan tiket
type Response struct {
	Penumpang string  `json:"penumpang"` // Nama penumpang
	Tujuan    string  `json:"tujuan"`    // Kota tujuan
	Harga     float64 `json:"harga"`     // Harga tiket
}
