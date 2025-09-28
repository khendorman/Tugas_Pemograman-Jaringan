package services

import (
	"fmt"
	"perpustakaan/models"
)

type Perpustakaan struct {
	BukuList []models.Buku
}

// Tambah buku baru
func (p *Perpustakaan) TambahBuku(buku models.Buku) {
	p.BukuList = append(p.BukuList, buku)
	fmt.Println("Buku berhasil ditambahkan!")
}

// Lihat semua buku
func (p *Perpustakaan) LihatBuku() {
	fmt.Println("=== Daftar Buku ===")
	for _, b := range p.BukuList {
		fmt.Printf("[%d] %s - %s (%s)\n", b.ID, b.Judul, b.Penulis, b.Status)
	}
}

// Pinjam buku
func (p *Perpustakaan) PinjamBuku(id int) {
	for i, b := range p.BukuList {
		if b.ID == id {
			if b.Status == "Tersedia" {
				p.BukuList[i].Status = "Dipinjam"
				fmt.Println("Buku berhasil dipinjam!")
			} else {
				fmt.Println("Buku sedang dipinjam!")
			}
			return
		}
	}
	fmt.Println("Buku tidak ditemukan.")
}

// Kembalikan buku
func (p *Perpustakaan) KembalikanBuku(id int) {
	for i, b := range p.BukuList {
		if b.ID == id {
			if b.Status == "Dipinjam" {
				p.BukuList[i].Status = "Tersedia"
				fmt.Println("Buku berhasil dikembalikan!")
			} else {
				fmt.Println("Buku ini tidak sedang dipinjam.")
			}
			return
		}
	}
	fmt.Println("Buku tidak ditemukan.")
}
