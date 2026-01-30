package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Bus struct {
	BusID          string
	Route          string
	TotalSeats     int
	AvailableSeats int
}

func (b Bus) Display() {
	fmt.Printf(
		"Bus ID: %s | Route: %s | Total Seats: %d | Available Seats: %d\n",
		b.BusID, b.Route, b.TotalSeats, b.AvailableSeats,
	)
}

var reader = bufio.NewReader(os.Stdin)

func readInput() string {
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func main() {
	buses := []Bus{}

	for {
		fmt.Println("\n===== BUS MANAGEMENT SYSTEM =====")
		fmt.Println("1. Add Bus")
		fmt.Println("2. View Buses")
		fmt.Println("3. Book Seat")
		fmt.Println("4. Exit")
		fmt.Print("Choose option: ")

		choice := readInput()

		switch choice {
		case "1":
			fmt.Print("Enter Bus ID: ")
			busID := readInput()

			fmt.Print("Enter Route: ")
			route := readInput()

			fmt.Print("Enter Total Seats: ")
			seatsStr := readInput()
			totalSeats, _ := strconv.Atoi(seatsStr)

			buses = append(buses, Bus{
				BusID:          busID,
				Route:          route,
				TotalSeats:     totalSeats,
				AvailableSeats: totalSeats,
			})

			fmt.Println("✅ Bus added successfully!")

		case "2":
			if len(buses) == 0 {
				fmt.Println("❌ No buses available.")
			} else {
				fmt.Println("\n--- Bus List ---")
				for _, bus := range buses {
					bus.Display()
				}
			}

		case "3":
			fmt.Print("Enter Bus ID to book seat: ")
			busID := readInput()
			found := false

			for i := range buses {
				if buses[i].BusID == busID {
					found = true
					if buses[i].AvailableSeats > 0 {
						buses[i].AvailableSeats--
						fmt.Println("🎟️ Seat booked successfully!")
					} else {
						fmt.Println("❌ No seats available!")
					}
					break
				}
			}

			if !found {
				fmt.Println("❌ Bus not found!")
			}

		case "4":
			fmt.Println("👋 Exiting... Goodbye brother!")
			return

		default:
			fmt.Println("❌ Invalid choice!")
		}
	}
}
