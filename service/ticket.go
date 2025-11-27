package service

import (
	"errors"
	"pengecekan-tiket-gobus/data"
	"pengecekan-tiket-gobus/dto"
	"pengecekan-tiket-gobus/model"
	"strings"
)

type TicketService struct{}

// NewTicketService membuat instance baru TicketService
func NewTicketService() *TicketService {
	return &TicketService{}
}

// CheckTicket mengecek harga tiket berdasarkan destinasi
func (ts *TicketService) CheckTicket(req dto.Request) (*dto.Response, error) {
	// Validasi input
	if req.Name == "" {
		return nil, errors.New("nama penumpang harus diisi")
	}
	if req.Destination == "" {
		return nil, errors.New("tujuan harus diisi")
	}

	// Normalisasi input (capitalize first letter)
	destination := strings.Title(strings.ToLower(req.Destination))

	// Cari harga tiket
	price, exists := data.Destination[destination]
	if !exists {
		return nil, errors.New("destinasi tidak tersedia")
	}

	// Buat response
	response := &dto.Response{
		Penumpang: req.Name,
		Tujuan:    destination,
		Harga:     price,
	}

	return response, nil
}

// GetAvailableDestinations mengembalikan daftar destinasi yang tersedia
func (ts *TicketService) GetAvailableDestinations() map[string]float64 {
	return data.Destination
}

// CreateTicket membuat tiket baru
func (ts *TicketService) CreateTicket(req dto.Request) (*model.Ticket, error) {
	response, err := ts.CheckTicket(req)
	if err != nil {
		return nil, err
	}

	ticket := &model.Ticket{
		Penumpang: response.Penumpang,
		Tujuan:    response.Tujuan,
		Harga:     response.Harga,
	}

	return ticket, nil
}
