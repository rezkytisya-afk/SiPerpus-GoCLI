package main

import "fmt"

type Buku struct {
	ID          int
	Judul       string
	Kategori    string
	Penulis     string
	TahunTerbit int
	Tersedia    bool
}

var daftarBuku []Buku

func tambahBuku() {
	fmt.Println("\nTAMBAH BUKU BARU")
		
	var b Buku
	fmt.Print("Masukkan ID Buku: ")
	fmt.Scan(&b.ID)
	fmt.Print("Masukkan Judul Buku: ")
	fmt.Scan(&b.Judul)
	fmt.Print("Masukkan Kategori Buku: ")
	fmt.Scan(&b.Kategori)
	fmt.Print("Masukkan Penulis Buku: ")
	fmt.Scan(&b.Penulis)
	fmt.Print("Masukkan Tahun Terbit: ")
	fmt.Scan(&b.TahunTerbit)

	b.Tersedia = true
	
	daftarBuku = append(daftarBuku, b)

	fmt.Println("Buku berhasil ditambahkan!")
}

func tampilBuku() {
	fmt.Println("\nDAFTAR KOLEKSI BUKU")
	
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada buku yang terdaftar.")
		return
	}
	for i := 0; i < len(daftarBuku); i++ {
		status := "Tersedia"
		if !daftarBuku[i].Tersedia {
			status = "Dipinjam"
		}
		fmt.Printf("Buku Ke-%d\n", i+1)
		fmt.Printf("ID Buku      : %d\n", daftarBuku[i].ID)
		fmt.Printf("Judul Buku   : %s\n", daftarBuku[i].Judul)
		fmt.Printf("Kategori     : %s\n", daftarBuku[i].Kategori)
		fmt.Printf("Penulis      : %s\n", daftarBuku[i].Penulis)
		fmt.Printf("Tahun Terbit : %d\n", daftarBuku[i].TahunTerbit)
		fmt.Printf("Status       : %s\n", status)
	}
}

func ubahBuku() {
	fmt.Println("\nUBAH DATA BUKU")
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada buku yang terdaftar.")
		return
	}
	var idCari int
	fmt.Print("Masukkan ID Buku yang ingin diubah: ")
	fmt.Scan(&idCari)

	ketemu := false
	for i := 0; i < len(daftarBuku); i++ {
		if daftarBuku[i].ID == idCari {
			ketemu = true
			fmt.Print("Masukkan Judul Baru: ")
			fmt.Scan(&daftarBuku[i].Judul)
			fmt.Print("Masukkan Kategori Baru: ")
			fmt.Scan(&daftarBuku[i].Kategori)
			fmt.Print("Masukkan Penulis Baru: ")
			fmt.Scan(&daftarBuku[i].Penulis)
			fmt.Print("Masukkan Tahun Terbit Baru: ")
			fmt.Scan(&daftarBuku[i].TahunTerbit)
			fmt.Println("Data buku berhasil diperbarui!")
			break
		}
	}
	if !ketemu {
		fmt.Println("Buku tidak ditemukan.")
	}
}

func hapusBuku() {
	fmt.Println("\nHAPUS BUKU")
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada buku yang terdaftar.")
		return
	}
	var idCari int
	fmt.Print("Masukkan ID Buku yang ingin dihapus: ")
	fmt.Scan(&idCari)

	ketemu := false
	for i := 0; i < len(daftarBuku); i++ {
		if daftarBuku[i].ID == idCari {
			ketemu = true
			
			daftarBuku = append(daftarBuku[:i], daftarBuku[i+1:]...)
			
			fmt.Println("Buku berhasil dihapus!")
			break
		}
	}
	if !ketemu {
		fmt.Println("Buku tidak ditemukan.")
	}
}

func cariBukuSequential() {
	fmt.Println("\nCARI BUKU BERDASARKAN JUDUL (SEQUENTIAL SEARCH)")
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada buku yang terdaftar.")
		return
	}

	var judulCari string
	fmt.Print("Masukkan Judul Buku yang dicari: ")
	fmt.Scan(&judulCari)

	ketemu := false
	for i := 0; i < len(daftarBuku); i++ {
		if daftarBuku[i].Judul == judulCari {
			ketemu = true
			fmt.Println("Buku Ditemukan!")
			fmt.Printf("ID Buku      : %d\n", daftarBuku[i].ID)
			fmt.Printf("Judul        : %s\n", daftarBuku[i].Judul)
			fmt.Printf("Kategori     : %s\n", daftarBuku[i].Kategori)
			fmt.Printf("Penulis      : %s\n", daftarBuku[i].Penulis)
			fmt.Printf("Tahun Terbit : %d\n", daftarBuku[i].TahunTerbit)
			break
		}
	}

	if !ketemu {
		fmt.Println("Buku dengan judul tersebut tidak ditemukan.")
	}
}

func urutBukuSelection() {
	fmt.Println("\nURUTKAN BUKU BERDASARKAN TAHUN (SELECTION SORT)")
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada buku untuk diurutkan.")
		return
	}

	for i := 0; i < len(daftarBuku)-1; i++ {
		idxMin := i
		for j := i + 1; j < len(daftarBuku); j++ {
			if daftarBuku[j].TahunTerbit < daftarBuku[idxMin].TahunTerbit {
				idxMin = j 
			}
		}
		temp := daftarBuku[i]
		daftarBuku[i] = daftarBuku[idxMin]
		daftarBuku[idxMin] = temp
	}

	fmt.Println("Koleksi buku berhasil diurutkan berdasarkan tahun terbit tertua!")
}

func urutBukuSelectionID() {
	for i := 0; i < len(daftarBuku)-1; i++ {
		idxMin := i
		for j := i + 1; j < len(daftarBuku); j++ {
			if daftarBuku[j].ID < daftarBuku[idxMin].ID {
				idxMin = j
			}
		}
		daftarBuku[i], daftarBuku[idxMin] = daftarBuku[idxMin], daftarBuku[i]
	}
}

func cariBukuBinary() {
	fmt.Println("\nCARI BUKU BERDASARKAN ID (BINARY SEARCH)")
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada buku yang terdaftar.")
		return
	}
	var idCari int
	fmt.Print("Masukkan ID Buku yang dicari: ")
	fmt.Scan(&idCari)

	kiri := 0
	kanan := len(daftarBuku) - 1
	ketemu := false

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2

		if daftarBuku[tengah].ID == idCari {
			ketemu = true
			fmt.Println("\nBuku Ditemukan!")
			fmt.Printf("ID: %d | Judul: %s | Kategori: %s | Penulis: %s | Tahun: %d\n", 
				daftarBuku[tengah].ID, daftarBuku[tengah].Judul, daftarBuku[tengah].Kategori, 
				daftarBuku[tengah].Penulis, daftarBuku[tengah].TahunTerbit)
			break
		} else if daftarBuku[tengah].ID < idCari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	if !ketemu {
		fmt.Println("Buku dengan ID tersebut tidak ditemukan.")
	}
}

func tampilStatistik() {
	fmt.Println("\nSTATISTIK PERPUSTAKAAN")
	if len(daftarBuku) == 0 {
		fmt.Println("Belum ada data buku untuk dihitung statistik.")
		return
	}

	totalTersedia := 0
	totalDipinjam := 0
	jumlahNovel := 0
	jumlahEdukasi := 0
	jumlahLainnya := 0

	for i := 0; i < len(daftarBuku); i++ {
		if daftarBuku[i].Tersedia {
			totalTersedia = totalTersedia + 1
		} else {
			totalDipinjam = totalDipinjam + 1
		}

		if daftarBuku[i].Kategori == "Novel" {
			jumlahNovel = jumlahNovel + 1
		} else if daftarBuku[i].Kategori == "Edukasi" {
			jumlahEdukasi = jumlahEdukasi + 1
		} else {
			jumlahLainnya = jumlahLainnya + 1
		}
	}

	fmt.Println("A. Status Koleksi:")
	fmt.Println("   - Total Buku Tersedia :", totalTersedia)
	fmt.Println("   - Total Buku Dipinjam  :", totalDipinjam)
	fmt.Println("   - Total Semua Koleksi  :", len(daftarBuku))
	
	fmt.Println("\nB. Jumlah Buku Per Kategori:")
	fmt.Println("   - Kategori Novel       :", jumlahNovel)
	fmt.Println("   - Kategori Edukasi     :", jumlahEdukasi)
	fmt.Println("   - Kategori Lainnya     :", jumlahLainnya)
}

func dataDummy() { 
	daftarBuku = append(daftarBuku, Buku{ID: 101, Judul: "LaskarPelangi", Kategori: "Novel", Penulis: "AndreaHirata", TahunTerbit: 2005, Tersedia: true})
	daftarBuku = append(daftarBuku, Buku{ID: 102, Judul: "AlgoritmaKeren", Kategori: "Edukasi", Penulis: "DosenAlpro", TahunTerbit: 2020, Tersedia: true})
	daftarBuku = append(daftarBuku, Buku{ID: 103, Judul: "Dilan1990", Kategori: "Novel", Penulis: "PidiBaiq", TahunTerbit: 2014, Tersedia: false})
}

func main() {
	dataDummy()
	
	var pilihan int
	
	for {
		fmt.Println("\nSIPERPUS")
		fmt.Println("1. Tambah Buku Baru")
		fmt.Println("2. Tampilkan Semua Buku")
		fmt.Println("3. Ubah Data Buku")
		fmt.Println("4. Hapus Buku")
		fmt.Println("5. Cari Buku sesuai Judul (Sequential Search)")
		fmt.Println("6. Urutkan Buku (Selection Sort)")
		fmt.Println("7. Cari Buku sesuai ID (Binary Search)")
		fmt.Println("8. Tampilkan Statistik Perpustakaan")
		fmt.Println("9. Keluar Aplikasi")
		fmt.Print("Pilih menu (1-9): ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahBuku()
		} else if pilihan == 2 {
			tampilBuku()
		} else if pilihan == 3 {
			ubahBuku()
		} else if pilihan == 4 {
			hapusBuku()
		} else if pilihan == 5 {
			cariBukuSequential()
		} else if pilihan == 6 {
			urutBukuSelection()
		} else if pilihan == 7 {
			cariBukuBinary()
		} else if pilihan == 8 {
			tampilStatistik()
		} else if pilihan == 9 {
			fmt.Println("Terima kasih! Sampai jumpa.")
			break
		} else {
			fmt.Println("Pilihan tidak valid!")
		}
	}
}