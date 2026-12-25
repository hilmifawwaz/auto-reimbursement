# Nota Dinas

**Nota Dinas** adalah aplikasi desktop macOS yang membantu tim HRD memeriksa pengajuan penggantian biaya (*reimbursement*) perjalanan dinas karyawan. HRD dapat mencocokkan nominal yang diajukan dengan total nota dalam rupiah, menelusuri selisih, dan meninjau pengeluaran yang perlu diklarifikasi sebelum memutuskan penggantian biaya.

## Cara Nota Dinas membantu HRD

1. **Membaca bukti pengeluaran.** HRD memasukkan nama karyawan, kota asal dan tujuan, tanggal berangkat dan pulang, serta nominal pengajuan. Tesseract membaca teks nota di Mac sambil HRD melanjutkan pekerjaan lain. HRD dapat mengisi rincian transaksi secara manual atau menggunakan model AI yang dikonfigurasi perusahaan.
2. **Mencocokkan nominal.** Aplikasi menjumlahkan nota yang disertakan, menghitung selisih dengan pengajuan, dan mengecualikan salinan file yang identik dalam pengajuan yang sama. Total ditandai sementara jika masih ada nota yang menunggu pemrosesan atau perlu dilengkapi.
3. **Meninjau temuan.** Bagian **Hal yang perlu diperhatikan** menampilkan alasan pemeriksaan, misalnya tanggal transaksi di luar periode dinas atau biaya makan di atas batas perusahaan. HRD dapat membuka nota asli, mengoreksi hasil pembacaan, dan memeriksa kembali totalnya.

Sebagai contoh, pembelian makanan KAI seharga Rp55.000 dalam perjalanan Yogyakarta–Surabaya pada tanggal dinas tidak memicu peringatan batas konsumsi jika batasnya Rp60.000 per nota. Jika AI diaktifkan, model juga mempertimbangkan konteks perjalanan. **Keputusan akhir tetap pada HRD.** Menandai pengajuan sebagai sudah ditinjau tidak otomatis menyetujui atau membayarkan klaim.

## Pelindungan data pribadi dan UU PDP

Nota Dinas menerapkan sejumlah langkah teknis untuk mendukung prinsip dalam [Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi (UU PDP)](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf).

| Prinsip dan rujukan | Penerapan di Nota Dinas |
| --- | --- |
| Pembatasan dan tujuan pemrosesan (Pasal 16 ayat (2) huruf a dan b) | Antarmuka, backend, SQLite, dan OCR berjalan di Mac. Tanpa konfigurasi AI, HRD dapat menyelesaikan pemeriksaan secara offline. |
| Akurasi data (Pasal 16 ayat (2) huruf d) | HRD dapat membandingkan hasil pembacaan dengan nota asli dan memperbaiki rincian transaksi. Aplikasi menghitung ulang total setelah koreksi. |
| Keamanan data (Pasal 35) | Aplikasi membatasi akses folder dan salinan nota ke akun macOS pemilik, menyimpan API key di Keychain, dan mewajibkan HTTPS untuk server AI di luar loopback. |

**Data yang dikirim saat AI aktif.** Aplikasi mengirim teks OCR, kota asal dan tujuan, serta tanggal berangkat dan pulang ke server pilihan pengguna. Gambar asli, kolom nama karyawan, dan catatan formulir tidak dikirim. **Teks OCR sendiri masih dapat memuat data pribadi**, termasuk nama atau informasi pembayaran yang tercetak pada nota.

Untuk menjaga seluruh pemrosesan di Mac, gunakan mode manual atau model yang berjalan di perangkat yang sama tanpa meneruskan data ke layanan lain. Jika memakai server perusahaan, periksa tujuan pemrosesan, akses, pencatatan, dan retensi data di server tersebut.

**Penyimpanan lokal.** Database, hasil OCR, dan salinan nota berada di `~/Library/Application Support/Nota Dinas/`. API key disimpan per URL. Menonaktifkan penggunaan key tidak menghapus entri lama dari Keychain.

**Batas penerapan.** Fitur ini belum menjamin kepatuhan penuh terhadap UU PDP. Aplikasi belum menyediakan enkripsi penyimpanan di tingkat aplikasi, penghapusan otomatis, jejak audit formal, atau kontrol akses terpisah dari akun macOS. Sebelum menggunakan data karyawan, perusahaan perlu menetapkan dasar pemrosesan sesuai Pasal 20 serta mengatur akses, enkripsi perangkat, pencadangan, retensi, dan penghapusan data.

## Instalasi

Build lokal ini menargetkan Apple Silicon dengan macOS 26. Ekstrak `bin/NotaDinas.zip`, pindahkan **Nota Dinas.app** ke Applications dan buka. Mesin Tesseract ditautkan secara statis. Data bahasa Indonesia dan Inggris ada dalam bundle. Pengguna akhir tidak perlu memasang Homebrew, Go atau Tesseract.

Build memakai tanda tangan ad hoc. Gatekeeper dapat memblokir salinan dari perangkat lain. Untuk distribusi perusahaan, gunakan sertifikat Developer ID, notarization dan uji di seluruh versi macOS sasaran. Library Homebrew di mesin build dapat menargetkan versi minor macOS yang lebih baru.

## Pemakaian

Pilih salah satu provider di **Pengaturan → Model AI**.

| Provider | Base URL dan perilaku |
| --- | --- |
| OpenAI Compatible (default) | Isi URL server, misalnya `http://localhost:11434/v1`. Pengaturan lama tetap menggunakan provider ini. Kosongkan URL, model, dan API key untuk mode manual. |
| OpenCode Go | URL otomatis terkunci ke `https://opencode.ai/inference/go/openai/v1`. Setiap permintaan menyertakan header `x-opencode-session` dengan awalan `ses_` dan 12 digit heksadesimal acak baru. |

**OpenCode Go adalah layanan eksternal.** Pastikan perusahaan mengizinkan pengiriman teks nota dan data perjalanan ke layanan tersebut sebelum mengaktifkannya.

1. Masukkan Model ID dan API key bila diperlukan. Kedua provider menggunakan POST ke `/chat/completions`. Pilih **Tes koneksi** untuk mengirim pesan sintetis, lalu simpan pengaturan.
2. Bila ada kebijakan perusahaan, isi batas konsumsi per nota. Kosong berarti tanpa batas tetap. Perubahan batas juga mengubah tampilan temuan pengajuan lama.
3. Pilih **Pengajuan baru**. Isi data perjalanan, tanggal inklusif dan nominal rupiah bulat. Pilih 1–100 file JPG, JPEG, PNG, HEIC atau PDF. Satu nota per file, maksimal 25 MB dan 10 halaman per PDF. Simpan untuk memulai antrean.
4. Buka detail. Nota yang gagal, sedang diproses atau dikecualikan tidak masuk total. Salinan dengan isi file identik dalam pengajuan yang sama otomatis dikecualikan. Foto berbeda dari nota yang sama perlu diperiksa manual.
5. Pilih **Periksa** untuk melihat dokumen asli di Preview, teks OCR, hasil model dan rincian. Simpan koreksi manual atau jalankan ulang analisis. Jika teks sudah tersedia, percobaan ulang AI menggunakan teks tersimpan. Periksa kembali temuan kontekstual saat mengoreksi data.
6. Setelah verifikasi, tandai sudah ditinjau. Perubahan nota membuka kembali tinjauan. Status ini hanya mencatat pemeriksaan HRD. Proses tertunda dilanjutkan saat aplikasi dibuka kembali.

Selisih dihitung dari pengajuan dikurangi total nota yang disertakan. Validasi tanggal, nominal, batas konsumsi, dan duplikasi file berjalan di Go. Kewajaran lokasi, jenis belanja pribadi serta relevansi konsumsi saat transit bergantung pada model dan masukan HRD. Skor OCR di bawah 70 memicu pengingat verifikasi. Hasil AI dapat keliru.

## Development dengan Wails 3

Jalankan perintah berikut dari root proyek setelah menyiapkan dependensi build di bawah. CLI yang diuji adalah Wails v3.0.0-beta.34.

```sh
wails3 dev
```

Wails memantau file Go (kecuali tes), HTML, CSS dan JavaScript. Setiap perubahan memicu build ulang serta restart aplikasi karena UI disematkan dalam executable. Simpan formulir sebelum mengubah kode. Tidak diperlukan Vite atau npm. Hentikan dengan Ctrl+C.

Mode development menggunakan `bin/NotaDinasDev.app`, data terpisah di `~/Library/Application Support/NotaDinasDev/`, dan entri Keychain tersendiri. Kedua mode memuat data bahasa dari Resources di dalam bundle masing-masing.

| Perintah | Hasil |
| --- | --- |
| `wails3 build` | Build production di `bin/Nota Dinas.app` |
| `wails3 package` | Build production dan arsip `bin/NotaDinas.zip` |
| `wails3 task test` | Pengujian Go dengan dependensi OCR |

## Build dan pengujian

Gunakan Mac dengan Xcode Command Line Tools, Go 1.26, Homebrew dan arsip statis dependensi OCR. Jalankan dari root proyek.

```sh
brew install tesseract tesseract-lang leptonica
./build.sh test
./build.sh
```

Tes integrasi menggunakan cupsfilter untuk PDF sintetis, Tesseract asli, SQLite temporer dan server HTTP loopback tiruan. Skrip build memeriksa ketergantungan Homebrew, melakukan ad hoc signing dan menghasilkan bundle serta ZIP di bin. Periksa kembali lisensi dependensi sebelum distribusi publik.
