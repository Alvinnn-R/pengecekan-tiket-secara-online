package handler

import (
	"bufio"
	"fmt"
	"os"
	"pengecekan-tiket-gobus/dto"
	"pengecekan-tiket-gobus/service"
	"strings"
)

type TicketHandler struct {
	ticketService *service.TicketService
	scanner       *bufio.Scanner
}

// NewTicketHandler membuat instance baru TicketHandler
func NewTicketHandler(ticketService *service.TicketService) *TicketHandler {
	return &TicketHandler{
		ticketService: ticketService,
		scanner:       bufio.NewScanner(os.Stdin),
	}
}

// CheckTicket handler untuk pengecekan tiket
func (th *TicketHandler) CheckTicket() {
	fmt.Println("\n=== Cek Harga Tiket ===")

	// Input nama penumpang
	fmt.Print("Nama Penumpang: ")
	th.scanner.Scan()
	name := strings.TrimSpace(th.scanner.Text())

	// Input tujuan
	fmt.Print("Tujuan: ")
	th.scanner.Scan()
	destination := strings.TrimSpace(th.scanner.Text())

	// Buat request
	req := dto.Request{
		Name:        name,
		Destination: destination,
	}

	// Panggil service
	response, err := th.ticketService.CheckTicket(req)
	if err != nil {
		fmt.Printf("\n❌ Error: %s\n", err.Error())
		return
	}

	// Tampilkan hasil
	th.displayResult(response)
}

// displayResult menampilkan hasil pengecekan tiket
func (th *TicketHandler) displayResult(response *dto.Response) {
	fmt.Println("\n=== Harga Tiket ===")
	fmt.Printf("Penumpang : %s\n", response.Penumpang)
	fmt.Printf("Tujuan    : %s\n", response.Tujuan)
	fmt.Printf("Harga     : Rp %.2f\n", response.Harga)
	fmt.Println("==================")
}

// ShowAvailableDestinations menampilkan daftar destinasi yang tersedia
func (th *TicketHandler) ShowAvailableDestinations() {
	destinations := th.ticketService.GetAvailableDestinations()

	fmt.Println("\n=== Daftar Destinasi Tersedia ===")
	for city, price := range destinations {
		fmt.Printf("- %s: Rp %.2f\n", city, price)
	}
	fmt.Println("=================================")
}
