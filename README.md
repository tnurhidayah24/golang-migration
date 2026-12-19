# Go GraphQL dan PostgreSQL

## Menjalankan aplikasi

Dari PowerShell di folder proyek, buat konfigurasi hanya untuk instalasi baru.
Jika `.env` sudah berisi `JWT_SECRET`, lewati langkah ini.

```powershell
if (Test-Path .env) { throw "File .env sudah ada" }
$bytes = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$key = [BitConverter]::ToString($bytes).Replace('-', '').ToLowerInvariant()
(Get-Content .env.example) -replace '^JWT_SECRET=$', ("JWT_SECRET=" + $key) | Set-Content -Encoding ascii .env
```

Untuk migrasi dari versi API_TOKEN, buat kunci acak baru dengan cara di atas,
lalu ganti baris API_TOKEN di .env dengan JWT_SECRET tanpa menimpa pengaturan lain.
Jangan memakai kembali token lama. JWT_SECRET hanya untuk server. Jangan
menyalinnya ke klien atau membagikan keluaran `docker compose config`.

```powershell
docker compose up -d --build
docker compose exec app ./golang-migration create-user kamu@example.com
```

Masukkan password unik sepanjang 15–256 byte saat diminta. Input disembunyikan.
Perintah ini hanya membuat akun baru. Email yang sudah ada tidak ditimpa.
Untuk Go lokal gunakan `docker compose stop app`, `docker compose up -d db`,
`go run . create-user kamu@example.com`, lalu `go run .`.

## Login

Buka http://localhost:8000/ dalam mode development. Kosongkan HTTP HEADERS
dengan `{}`. Jalankan satu operasi per tab. Sebelum login, Playground mungkin
menampilkan "Server cannot be reached" karena introspeksi memerlukan autentikasi.

```graphql
mutation Login($input: LoginInput!) {
  login(input: $input) {
    access_token
    refresh_token
    expires_in
  }
}
```

Di QUERY VARIABLES masukkan email dan password yang dipakai saat membuat akun.

```json
{
  "input": {
    "email": "kamu@example.com",
    "password": "GANTI_DENGAN_PASSWORD_SENDIRI"
  }
}
```

Playground dapat menyimpan riwayat dan header di browser. Gunakan akun lokal
dan jangan membagikan tangkapan layar berisi password atau token.

## Membaca data

Di HTTP HEADERS masukkan access_token hasil login.

```json
{ "Authorization": "Bearer ACCESS_TOKEN" }
```

```graphql
{
  view_testing {
    id
    name
    testing_type_id
    testing_type_name
  }
}
```

Secara default, semua akun aktif dapat membaca `view_testing` hingga 100 baris.
Docs dan Schema tersedia di development setelah autentikasi.

## Refresh token

Refresh tidak memerlukan header Authorization. Gunakan refresh_token terbaru di QUERY VARIABLES.

```graphql
mutation Refresh($token: String!) {
  refreshToken(refresh_token: $token) {
    access_token
    refresh_token
    expires_in
  }
}
```

```json
{ "token": "REFRESH_TOKEN_TERBARU" }
```

Simpan kedua token baru dan perbarui HTTP HEADERS. Access token berlaku maksimal
15 menit. Sesi berakhir 7 hari sejak login. Setiap refresh token hanya bisa dipakai
sekali. Pemakaian ulang mencabut seluruh sesi, jadi hindari refresh paralel.
Access token sebelumnya tetap berlaku sampai kedaluwarsa atau sesi dicabut.

## Logout

Gunakan access token yang masih aktif di HTTP HEADERS.

```graphql
mutation {
  logout {
    success
  }
}
```

Logout mencabut semua token sesi tersebut. Sesi lain tetap aktif. Jika access token
kedaluwarsa, lakukan refresh dahulu. Hapus token dan variabel sensitif dari Playground.

## Mengatur akses query dan mutation

Daftarkan field di `app/graphql/schema/root-query.go` atau
`app/graphql/schema/root-mutation.go`. Aturan mengikuti jenis operasi dan nama
field asli, termasuk ketika klien memakai alias. Contoh pilihan untuk satu field
(gunakan salah satu):

```go
"view_testing": middleware.Auth(testingSchema.ViewTestingSchema()),
"view_testing": middleware.Role("admin", testingSchema.ViewTestingSchema()),
"view_testing": middleware.Public(testingSchema.ViewTestingSchema()),
```

- `Public` melewati pemeriksaan access token. Login tetap memeriksa password dan refreshToken memeriksa refresh token.
- `Auth` meminta sesi aktif. Ini juga berlaku jika field didaftarkan tanpa pembungkus.
- `Role` meminta sesi aktif dan nama role yang sama persis. Token tidak valid menghasilkan HTTP 401, role yang tidak sesuai menghasilkan HTTP 403.

Setiap akun memiliki satu role. Akun baru dan akun yang sudah ada saat migrasi
mendapat `user`. Ubah melalui terminal dengan email akun yang sudah terdaftar.

```powershell
docker compose exec app ./golang-migration set-role kamu@example.com admin
```

Untuk mengembalikan role, ganti `admin` dengan `user`. Perubahan berlaku pada
request berikutnya. Jika mengubah kode root schema, bangun ulang aplikasi
dengan `docker compose up -d --build --no-deps app`. Hak akses field tidak
memeriksa kepemilikan baris. Gunakan `auth.CurrentUser(p.Context)` di resolver
untuk mendapatkan UserID dan Role saat perlu membatasi data per pengguna.

## Menambah mutation

Ikuti pola `LoginSchema()` di `app/graphql/schema/auth/auth.go`. Buat fungsi
schema per operasi di folder fitur terkait, lalu hubungkan ke resolver dan
tipe hasilnya. Misalnya, setelah membuat `CreateTestingSchema()`, impor
`testingSchema` seperti di `root-query.go` dan tambahkan baris berikut ke
`mutationFields` di `app/graphql/schema/root-mutation.go`.

```go
"createTesting": middleware.Role("admin", testingSchema.CreateTestingSchema()),
```

Middleware membaca daftar ini otomatis. Pada konfigurasi awal hanya `login`
dan `refreshToken` yang ditandai publik.

## Alur kode dan error API

Root schema menentukan akses. Resolver menerjemahkan input dan hasil GraphQL.
Service di `app/service/auth` dan `app/service/testing` menjalankan aturan bisnis.
Repository di `app/database/repo` menangani SQL. Untuk mengambil pengguna aktif,
impor `github.com/tnurhidayah24/golang-migration/app/service/auth`.

Gunakan `errors[0].extensions.code` untuk menentukan tindakan frontend. Contoh
respons HTTP 401 saat login gagal:

```json
{"errors":[{"message":"Email atau password salah.","extensions":{"code":"INVALID_CREDENTIALS","status":401}}]}
```

| Status | Kode | Tindakan |
| --- | --- | --- |
| 400 | INVALID_JSON, VALIDATION_ERROR | Periksa body, operasi dan variabel |
| 401 | UNAUTHORIZED, INVALID_TOKEN | Periksa header atau login kembali |
| 401 | INVALID_CREDENTIALS | Periksa email dan password |
| 401 | TOKEN_EXPIRED | Gunakan refresh token terbaru |
| 401 | INVALID_REFRESH_TOKEN | Login kembali |
| 403 | FORBIDDEN | Periksa role pengguna |
| 413, 415 | PAYLOAD_TOO_LARGE, UNSUPPORTED_MEDIA_TYPE | Periksa ukuran dan Content-Type |
| 429 | RATE_LIMITED | Tunggu sesuai Retry-After |
| 500, 504 | INTERNAL_SERVER_ERROR, TIMEOUT | Periksa layanan sebelum mengulangi operasi |

Daftarkan error yang aman untuk klien di `app/exception/errors.go`. API
mengembalikan error pertama. Detail error internal tidak dikirim ke klien.

## Konfigurasi

Pengaturan dibaca sekali saat startup melalui `app/config`. Variabel proses
didahulukan dari `.env`. Nilai opsional berikut berlaku jika tidak diatur.

| Variabel | Default | Fungsi |
| --- | --- | --- |
| ACCESS_TOKEN_TTL | 15m | Masa berlaku access token |
| SESSION_TTL | 168h | Batas umur sesi sejak login |
| QUERY_TIMEOUT | 5s | Batas waktu context GraphQL dan database |
| API_RATE_LIMIT | 120 | Request per menit per IP |
| LOGIN_RATE_LIMIT | 5 | Percobaan login per menit per IP |
| DB_SSLMODE | disable | Mode TLS PostgreSQL untuk lingkungan lokal |
| ACTIVE_PORT | 8000 | Port HTTP di host |

Gunakan durasi Go dalam kelipatan detik, misalnya `30s`, `15m`, atau `24h`.
ACCESS_TOKEN_TTL tidak boleh melebihi SESSION_TTL. Setelah mengubah .env,
jalankan `docker compose up -d app` atau mulai ulang proses Go lokal.

- `APP_ENV=development` mengaktifkan Playground, introspeksi terautentikasi, dan seeder contoh.
- `APP_ENV=production` menonaktifkan ketiganya. Ini juga mode default jika APP_ENV kosong.
- Batas per IP dihitung per proses, termasuk login berhasil. Klien di balik proxy dapat berbagi kuota.
- Body JSON dibatasi 16 KiB. Kirim POST ke `/`. Satu request hanya boleh berisi satu operasi dengan satu field utama.
- PostgreSQL menyimpan akun, sesi dan hash refresh token di schema `auth`. Baris sesi kedaluwarsa tidak dihapus otomatis.
- Gunakan HTTPS, database dan kunci terpisah untuk produksi. Mengganti JWT_SECRET membatalkan tanda tangan access token lama. Refresh token tetap berlaku sampai sesi dicabut atau kedaluwarsa.
