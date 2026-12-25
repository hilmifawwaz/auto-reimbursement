# Notadin

*Dari Nota Jadi Data.*

**Notadin** adalah aplikasi desktop macOS yang membantu tim HRD memeriksa pengajuan penggantian biaya (*reimbursement*) perjalanan dinas karyawan. HRD dapat mencocokkan nominal yang diajukan dengan total nota dalam rupiah, menelusuri selisih, dan meninjau pengeluaran yang perlu diklarifikasi sebelum memutuskan penggantian biaya.

## Cara Notadin membantu HRD

1. **Membaca bukti pengeluaran.** HRD memasukkan nama karyawan, kota asal dan tujuan, tanggal berangkat dan pulang, serta nominal pengajuan. Aplikasi memisahkan area nota yang memiliki jarak cukup jelas pada setiap halaman. Tesseract membaca setiap area di Mac sambil HRD melanjutkan pekerjaan lain. HRD dapat mengisi rincian transaksi secara manual atau menggunakan model AI yang dikonfigurasi perusahaan.
2. **Mencocokkan nominal.** Aplikasi menjumlahkan nota yang disertakan, menghitung selisih dengan pengajuan, dan mengecualikan salinan file yang identik dalam pengajuan yang sama. Total ditandai sementara jika masih ada nota yang menunggu pemrosesan atau keputusan izin AI.
3. **Meninjau temuan.** Bagian **Hal yang perlu diperhatikan** menampilkan alasan pemeriksaan, misalnya tanggal transaksi di luar periode dinas atau biaya makan di atas batas perusahaan. HRD dapat membuka nota asli, mengoreksi hasil pembacaan, dan memeriksa kembali totalnya.

Sebagai contoh, pembelian makanan KAI seharga Rp55.000 dalam perjalanan Yogyakarta–Surabaya pada tanggal dinas tidak memicu peringatan batas konsumsi jika batasnya Rp60.000 per nota. Jika AI diaktifkan, model juga mempertimbangkan konteks perjalanan. **Keputusan akhir tetap pada HRD.** Menandai pengajuan sebagai sudah ditinjau tidak otomatis menyetujui atau membayarkan klaim.

## Pelindungan data pribadi dan UU PDP

Notadin menerapkan sejumlah langkah teknis untuk mendukung prinsip dalam [Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi (UU PDP)](https://peraturan.bpk.go.id/Download/224884/UU_Nomor_27_Tahun_2022.pdf).

| Prinsip dan rujukan | Penerapan di Notadin |
| --- | --- |
| Pembatasan dan tujuan pemrosesan (Pasal 16 ayat (2) huruf a dan b) | Antarmuka, backend, SQLite, dan OCR berjalan di Mac. Tanpa konfigurasi AI, HRD dapat menyelesaikan pemeriksaan secara offline. |
| Akurasi data (Pasal 16 ayat (2) huruf d) | HRD dapat membandingkan hasil pembacaan dengan nota asli dan memperbaiki rincian transaksi. Aplikasi menghitung ulang total setelah koreksi. |
| Keamanan data (Pasal 35) | Aplikasi membatasi akses folder dan salinan nota ke akun macOS pemilik, mengenkripsi API key dengan AES-256-GCM, dan mewajibkan HTTPS untuk server AI di luar loopback. |

**Data yang dikirim setelah izin AI diberikan.** Aplikasi mengirim teks OCR, kota asal dan tujuan, serta tanggal berangkat dan pulang ke server pilihan pengguna. Kolom nama karyawan dan catatan formulir tidak disertakan. Saat vision digunakan, aplikasi juga mengirim gambar JPEG area bukti, yang dapat mencakup satu halaman penuh. **Teks OCR sendiri masih dapat memuat data pribadi**, termasuk nama atau informasi pembayaran yang tercetak pada nota.

**Izin AI per pengajuan.** Centang **Lakukan analisa dengan AI** untuk melanjutkan OCR ke analisis teks dan gambar secara otomatis. Izin berlaku untuk seluruh bukti dan analisis ulang pada URL server yang sama, termasuk localhost. Perubahan URL memerlukan izin baru.

Jika tidak dicentang, aplikasi menjalankan OCR lokal dahulu. Pada detail pengajuan, pilih **Izinkan analisis AI** atau **Selesaikan dengan OCR saja**. Aplikasi tidak mengirim teks maupun gambar bukti sebelum izin diberikan. Jika server belum dikonfigurasi, aplikasi hanya melakukan OCR tanpa meminta izin. Antrean tetap berjalan saat aplikasi diminimalkan dan dilanjutkan saat aplikasi dibuka kembali setelah ditutup.

Untuk menjaga seluruh pemrosesan di Mac, gunakan mode manual atau model yang berjalan di perangkat yang sama tanpa meneruskan data ke layanan lain. Jika memakai server perusahaan, periksa tujuan pemrosesan, akses, pencatatan, dan retensi data di server tersebut.

**Penyimpanan lokal.** Database, hasil OCR, dan salinan nota berada di `~/Library/Application Support/Notadin/`. Aplikasi menyimpan API key aktif di SQLite menggunakan AES-256-GCM dengan nonce acak dan mengikatnya ke provider serta URL server. Kunci enkripsi acak 32 byte berada di file `.masterkey` dengan izin `0600` pada folder tersebut. Akses ke database sekaligus file kunci memungkinkan dekripsi. Lindungi keduanya, termasuk salinan cadangannya.

**Pembaruan ke Notadin.** Jika folder Notadin belum ada, aplikasi tetap menggunakan folder data versi lama di `~/Library/Application Support/` agar riwayat dan API key tetap tersedia. Mode development dan production tetap menggunakan folder yang terpisah.

**Pembaruan dari versi Keychain.** Buka **Pengaturan**, masukkan kembali API key satu kali, lalu simpan. Aplikasi tidak membaca atau menghapus entri Keychain lama. Jika file kunci hilang, masukkan ulang API key agar aplikasi dapat membuat kunci baru. Mengosongkan kolom API key dan menonaktifkan penggunaan key tersimpan saat menyimpan pengaturan menghapus kredensial aktif. Mengganti provider atau URL juga tidak meneruskan key sebelumnya.

**Batas penerapan.** Fitur ini belum menjamin kepatuhan penuh terhadap UU PDP. Enkripsi tersebut hanya mencakup API key. Data karyawan, hasil OCR, dan dokumen belum dienkripsi di tingkat aplikasi. Aplikasi belum menyediakan penghapusan otomatis, jejak audit formal, atau kontrol akses terpisah dari akun macOS. Sebelum menggunakan data karyawan, perusahaan perlu menetapkan dasar pemrosesan sesuai Pasal 20 serta mengatur akses, enkripsi perangkat, pencadangan, retensi, dan penghapusan data.

## Instalasi

Build lokal ini menargetkan Apple Silicon dengan macOS 26. Ekstrak `bin/Notadin.zip`, pindahkan **Notadin.app** ke Applications dan buka. Mesin Tesseract ditautkan secara statis. Data bahasa Indonesia dan Inggris ada dalam bundle. Pengguna akhir tidak perlu memasang Homebrew, Go atau Tesseract.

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
3. Pilih **Pengajuan baru**. Isi data perjalanan, tanggal inklusif dan nominal rupiah bulat. Pilih 1–100 file JPG, JPEG, PNG, HEIC atau PDF. Setiap file dapat memuat beberapa nota, maksimal 25 MB dan 10 halaman per PDF. Usahakan ada ruang kosong di antara nota dan hindari tumpang tindih. Centang **Lakukan analisa dengan AI** untuk pemrosesan tanpa izin susulan. Klik **Simpan & proses**.
4. Lihat ringkasan **Analisis selesai** dan kartu merah di **Hal yang perlu diperhatikan**. Setiap kartu bukti menjelaskan temuan dan apakah nominal masuk total. **Lihat** membuka pratinjau dan informasi OCR. Koreksi dan penandaan **Tandai sudah ditinjau** bersifat opsional.
5. File identik otomatis dikecualikan. Bila dua bukti berpotensi mewakili transaksi yang sama, nominal kedua tidak dihitung. Pilih **Hitung sebagai transaksi berbeda** jika keduanya sah.
6. Pengajuan lama dapat dibuka tanpa pengiriman ulang ke AI. Gunakan **Lihat → Pindai ulang dokumen** untuk mengulang pemisahan nota lama bila diperlukan.

### Cara kerja OCR dan vision

PDF dirender per halaman dengan target 300 DPI dan sisi terpanjang maksimal 4200 piksel. Aplikasi menggunakan jarak antarblok untuk memisahkan nota, menyesuaikan kontras dan kemiringan ringan, kemudian membaca teks per area. Periksa dokumen asli jika jumlah bukti tidak sesuai. Nota berimpitan, tulisan tangan, dan kolom tabel dapat membuat pemisahan atau pembacaan keliru.

- **Model ID vision** opsional memakai server dan API key yang sama. Jika kosong, model utama harus mendukung gambar melalui `image_url` pada `/chat/completions`. Tes koneksi hanya menguji teks.
- **Ambang OCR** default 40. Skor di bawah ambang atau teks kosong memicu vision langsung. Pada skor 40 ke atas dengan ambang default, AI membaca teks terlebih dahulu. Hasil tidak lengkap, lebih dari satu transaksi dalam satu area, atau selisih rincian dan total dapat memicu vision. Skor OCR tinggi tidak menjamin nominal benar.
- Setiap area mendapatkan paling banyak satu percobaan vision otomatis per siklus. Jika gagal, hasil sementara dipertahankan untuk pemeriksaan. Tanpa AI, pembacaan teks tetap berjalan secara lokal dan HRD dapat melengkapi transaksi secara manual.
- Backend menghitung nominal dalam rupiah, memeriksa tanggal dan batas konsumsi, serta mencocokkan subtotal item, pajak, layanan, dan diskon bila tersedia. Selisih adalah pengajuan dikurangi total yang dihitung. Nama item yang buram, merchant yang hilang, atau tanggal yang tidak terbaca tetap dicatat tanpa menggugurkan nominal yang jelas. Jika vision menemukan total akhir yang jelas, angka tersebut diutamakan dibandingkan OCR. Nominal yang masih ambigu, tidak terbaca, atau bertentangan dengan penjumlahan rincian tidak masuk total. Temuan tidak menghambat penyelesaian analisis.

## Development dengan Wails 3

Jalankan perintah berikut dari root proyek setelah menyiapkan dependensi build di bawah. CLI yang diuji adalah Wails v3.0.0-beta.34.

```sh
wails3 dev
```

Wails memantau file Go (kecuali tes), HTML, CSS dan JavaScript. Setiap perubahan memicu build ulang serta restart aplikasi karena UI disematkan dalam executable. Simpan formulir sebelum mengubah kode. Tidak diperlukan Vite atau npm. Hentikan dengan Ctrl+C.

Mode development menggunakan `bin/NotadinDev.app`, data terpisah di `~/Library/Application Support/NotadinDev/`, dan file `.masterkey` tersendiri. Kedua mode memuat data bahasa dari Resources di dalam bundle masing-masing.

| Perintah | Hasil |
| --- | --- |
| `wails3 build` | Build production di `bin/Notadin.app` |
| `wails3 package` | Build production dan arsip `bin/Notadin.zip` |
| `wails3 task test` | Pengujian Go dengan dependensi OCR |

## Build dan pengujian

Gunakan Mac dengan Xcode Command Line Tools, Go 1.26, Homebrew dan arsip statis dependensi OCR. Jalankan dari root proyek.

```sh
brew install tesseract tesseract-lang leptonica
./build.sh test
./build.sh
```

Tes integrasi menggunakan cupsfilter untuk PDF sintetis, Tesseract asli, SQLite temporer dan server HTTP loopback tiruan. Skrip build memeriksa ketergantungan Homebrew, melakukan ad hoc signing dan menghasilkan bundle serta ZIP di bin. Periksa kembali lisensi dependensi sebelum distribusi publik.


Tes regresi opsional untuk PDF lokal dua halaman dengan susunan lima dan empat bukti dapat dijalankan dengan `NOTA_SAMPLE="/path/to/scan.pdf" GOFLAGS="-run=TestScanSample -v" ./build.sh test`. Tes ini hanya menjalankan pemrosesan gambar dan OCR lokal. Simpan dokumen dan hasil OCR pribadi di luar Git.
