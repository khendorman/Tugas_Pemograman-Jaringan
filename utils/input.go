package utils

import "fmt"

// Fungsi bantu untuk ambil input angka
func InputInt(pesan string) int {
	var num int
	fmt.Print(pesan)
	fmt.Scanln(&num)
	return num
}

// Fungsi bantu untuk ambil input string
func InputString(pesan string) string {
	var text string
	fmt.Print(pesan)
	fmt.Scanln(&text)
	return text
}
