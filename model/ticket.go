package model

// Ticket merepresentasikan data tiket bus
type Ticket struct {
	Penumpang string  `json:"penumpang"` // Nama penumpang
	Tujuan    string  `json:"tujuan"`    // Kota tujuan
	Harga     float64 `json:"harga"`     // Harga tiket
}
