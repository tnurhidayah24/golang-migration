# Go GraphQL lokal

Gunakan Docker Desktop dan PowerShell dari direktori proyek. Jika sudah ada
`.env` dengan `API_TOKEN`, langsung lanjut ke langkah menjalankan aplikasi.

## Konfigurasi pertama

Perintah ini membuat token acak 32 byte dan mengaktifkan editor lokal.

```powershell
if (Test-Path .env) { throw "File .env sudah ada" }
$bytes = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$token = [BitConverter]::ToString($bytes).Replace('-', '').ToLowerInvariant()
(Get-Content .env.example) -replace '^API_TOKEN=$', ("API_TOKEN=" + $token) | Set-Content -Encoding ascii .env
```

Simpan token secara privat. Output `docker compose config` dan inspeksi
container dapat menampilkan token. Gunakan `docker compose config --quiet`
untuk memeriksa konfigurasi tanpa mencetak nilainya.

## Menjalankan aplikasi

```powershell
docker compose up -d --build
```

Untuk menjalankan Go di Windows dengan PostgreSQL di Docker, hentikan
container aplikasi dengan `docker compose stop app`, jalankan
`docker compose up -d db`, lalu `go run .`.

Buka http://localhost:8000/ dan klik **HTTP HEADERS** di bawah editor GraphQL Playground.
Ganti `TOKEN_KAMU` dengan nilai `API_TOKEN` dari `.env` dan pertahankan kata `Bearer`.

```json
{"Authorization": "Bearer TOKEN_KAMU"}
```

Tempel `{ view_testing { id name testing_type_name } }` di panel kiri dan klik ▶.
Playground memuat aset dari jsDelivr. Jika Playground menyimpan token lama,
ganti nilai di **HTTP HEADERS** lalu muat ulang halaman.

## Mode aplikasi

| APP_ENV | Playground | Introspeksi, Docs dan Schema | Data contoh |
| --- | --- | --- | --- |
| development | Aktif | Perlu token valid | Dibuat jika belum ada |
| production | Nonaktif | Ditolak | Seeder tidak dijalankan |

Jika APP_ENV kosong atau tidak diatur, aplikasi memakai production. Nilai
lain yang tidak dikenali menghentikan startup. LOCAL_EDITOR sudah tidak dipakai.
Gunakan token berbeda dan database terpisah untuk production. Mengubah mode
tidak menghapus data contoh yang sudah ada.
Setelah mengganti token atau mode di .env, jalankan ulang Compose dengan
`docker compose up -d app` atau mulai ulang proses Go lokal.

## Memanggil API

Kirim POST ke `/` dengan header `Authorization: Bearer <API_TOKEN>` dan
`Content-Type: application/json`. Contoh isi request:

```json
{"query":"{ view_testing { id name testing_type_id testing_type_name } }"}
```

Token salah atau kosong menghasilkan HTTP 401. Batas per proses adalah 120
request terautentikasi per menit, 16 KiB per body, waktu eksekusi query
5 detik, dan maksimal 100 baris pertama berdasarkan ID. Untuk menambah
operasi, sesuaikan schema dan daftar izin di app/context/middleware.go.
Satu request hanya boleh berisi satu operasi. Fragment hanya diizinkan
untuk introspeksi di development.

Konfigurasi ini untuk satu pengguna lokal. Siapa pun dengan token memiliki
akses baca yang sama. Untuk layanan publik, gunakan HTTPS, identitas per
pengguna, otorisasi di resolver, dan akun database dengan hak terbatas.
