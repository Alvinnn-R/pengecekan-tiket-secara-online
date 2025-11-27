package dto

// Request untuk pengecekan tiket
type Request struct {
	Name        string `json:"name"`        // Nama penumpang
	Destination string `json:"destination"` // Kota tujuan
}
