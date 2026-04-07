# Web Crawler Menggunakan Golang & Playwright

## Fungsi dan Fitur Utama
### 1. Membuka Halaman (Headless Browser)
Tidak seperti perayap web biasa yang hanya mendownload kode dasar dari sebuah website, aplikasi ini menggunakan **Playwright** untuk mensimulasikan browser Google Chrome (Chromium) yang bekerja di latar belakang (tanpa memperlihatkan jendelanya).
* **Fungsinya:** Aplikasi ini bisa menjalankan *JavaScript* pada website tujuan. Sangat cocok dan andal untuk menarik data dari website modern saat ini seperti **SPA (Single Page Application)**, **PWA (Progressive Web App)**, atau **SSR (Server-Side Rendering)** karena perayap melihat tampilan utuh persis seperti yang dilihat oleh user.

### 2. Sabar Menunggu Sampai Halaman Muncul Sempurna (Wait Until Network Idle)
Aplikasi ini dibuat untuk mengetahui kapan sebuah halaman website benar-benar selesai dimuat. Ia tidak terburu-buru mengambil data; sebaliknya, perayap akan menunggu hingga proses pemuatan di latar belakang (seperti menarik gambar, memanggil data dari server/API, dll) selesai alias tidak ada lagi aktivitas jaringan (*network idle*).
* **Fungsinya:** Memastikan Anda mendapatkan teks HTML yang panjang dan berisikan semua konten utuh. Anda tidak akan lagi menemukan halaman kosong atau konten "Loading..." yang biasanya terjadi jika website memuat data yang berat.

### 3. Pembuatan Folder & Penamaan Berkas yang Rapi
Setelah berhasil mengambil tampilan utuh website, program ini dengan otomatis membuatkan sebuah dokumentasi folder bernama `output` jika belum ada.
* **Fungsinya:** Menyimpan hasil pekerjaannya dengan rapi. Setiap kode HTML website akan diberi nama menggunakan format yang mudah dibaca sesuai nama domainnya (misal: `cmlabs.co` akan disimpan dengan nama berkas `cmlabs_co.html`). Ini memudahkan Anda jika ingin memeriksa hasilnya satu persatu.

### 4. Eksekusi Lanjut Walau Ada Kendala (Error Handling)
Daftar web yang dikunjungi ada banyak, nah, jika ada salah satu web yang sedang bermasalah (server mati, domain salah, dll), program tidak akan mati secara tiba-tiba (*crash*).
* **Fungsinya:** Aplikasi akan melewatkan url yang bermasalah tersebut dengan memberikan pemberitahuan/catatan, lalu terus bekerja melanjutkan tugasnya merayapi sisa URL lain yang belum dikunjungi.

---

## Cara Menjalankan Aplikasi

1. Pastikan Anda sudah menginstal **Golang** di perangkat Anda.
2. Pasang semua kebutuhan sistem dengan mengetik pada terminal:
   ```bash
   go mod tidy
   ```
3. Jika Anda pertama kali menggunakan Playwright di laptop/komputer ini, pastikan untuk mengunduh browser bawaannya terlebih dahulu:
   ```bash
   go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps
   ```
4. Jalankan program dengan perintah:
   ```bash
   go run main.go
   ```
5. Periksa hasilnya! Berkas HTML akan tersimpan berdampingan pada folder `output/`.