package main

import (
	"fmt"
	"perpustakaan/models"
	"perpustakaan/services"
	"perpustakaan/utils"
)

func main() {
	p := services.Perpustakaan{}

	for {
		fmt.Println("\n=== Menu Perpustakaan ===")
		fmt.Println("1. Tambah Buku")
		fmt.Println("2. Lihat Buku")
		fmt.Println("3. Pinjam Buku")
		fmt.Println("4. Kembalikan Buku")
		fmt.Println("5. Keluar")

		pilihan := utils.InputInt("Pilih menu: ")

		switch pilihan {
		case 1:
			id := utils.InputInt("Masukkan ID Buku: ")
			judul := utils.InputString("Masukkan Judul Buku: ")
			penulis := utils.InputString("Masukkan Nama Penulis: ")
			b := models.Buku{ID: id, Judul: judul, Penulis: penulis, Status: "Tersedia"}
			p.TambahBuku(b)
		case 2:
			p.LihatBuku()
		case 3:
			id := utils.InputInt("Masukkan ID Buku yang ingin dipinjam: ")
			p.PinjamBuku(id)
		case 4:
			id := utils.InputInt("Masukkan ID Buku yang ingin dikembalikan: ")
			p.KembalikanBuku(id)
		case 5:
			fmt.Println("Terima kasih! Keluar dari program.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
