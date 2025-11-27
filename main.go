package main

import (
	"bufio"
	"fmt"
	"os"
	"pengecekan-tiket-gobus/handler"
	"pengecekan-tiket-gobus/service"
)

func main() {
	// Inisialisasi service
	ticketService := service.NewTicketService()

	// Inisialisasi handler
	ticketHandler := handler.NewTicketHandler(ticketService)

	// Scanner untuk input
	scanner := bufio.NewScanner(os.Stdin)

	// Main loop
	for {
		displayMenu()

		fmt.Print("Pilih menu (1-3): ")
		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			ticketHandler.CheckTicket()
		case "2":
			ticketHandler.ShowAvailableDestinations()
		case "3":
			fmt.Println("\nTerima kasih telah menggunakan layanan kami!")
			return
		default:
			fmt.Println("\n❌ Pilihan tidak valid! Silakan pilih 1-3.")
		}

		// Pause sebelum kembali ke menu
		fmt.Print("\nTekan Enter untuk kembali ke menu...")
		scanner.Scan()
	}
}

func displayMenu() {
	fmt.Println("\n=== SISTEM PENGECEKAN TIKET PT. GOBUS ===")
	fmt.Println("1. Cek Harga Tiket")
	fmt.Println("2. Lihat Daftar Destinasi")
	fmt.Println("3. Keluar")
	fmt.Println("=========================================")
}
