# MLM System - Backend Developer Test (Golang)

Proyek ini merupakan implementasi sistem Multi Level Marketing (MLM) menggunakan **Golang** dengan penyimpanan data di **MySQL**.  
Fitur utama meliputi manajemen member, migrasi member, perhitungan bonus, dan tampilan visual tree struktur MLM melalui web.

---

## Fitur
- **Tambah Member** (dengan validasi Parent ID)
- **Migrasi Member** (ganti parent)
- **Hitung Bonus Member**
- **Tampilkan Struktur MLM** dalam bentuk tree
- **Data Disimpan di MySQL** sehingga tidak hilang saat server restart
- **API & Web Interface** untuk testing

---

## Teknologi yang Digunakan
- **Golang** (net/http, html/template)
- **MySQL** (github.com/go-sql-driver/mysql)
- **HTML + Bootstrap** untuk tampilan web sederhana

---

## Instalasi

### 1. Clone Repository
```bash
git clone https://github.com/username/mlm-system.git
cd mlm-system

2. Install Dependency
go get github.com/go-sql-driver/mysql
go mod tidy

3. Setup Database MySQL
CREATE DATABASE mlm_system;
USE mlm_system;

CREATE TABLE members (
    id VARCHAR(50) PRIMARY KEY,
    parent_id VARCHAR(50),
    FOREIGN KEY (parent_id) REFERENCES members(id) ON DELETE SET NULL
);
Isi data awal:
INSERT INTO members (id, parent_id) VALUES
('A', NULL),
('B', 'A'),
('C', 'A'),
('D', 'B'),
('E', 'B'),
('F', 'C');

4. Konfigurasi Koneksi Database
dsn := "root:@tcp(127.0.0.1:3306)/mlm_system"


Endpoint API & Web
| Endpoint           | Method | Deskripsi                     |
| ------------------ | ------ | ----------------------------- |
| `/`                | GET    | Root handler                  |
| `/view`            | GET    | Tampilkan tree & tabel bonus  |
| `/add-member`      | POST   | Tambah member baru            |
| `/migrate-member`  | POST   | Migrasi member ke parent baru |
| `/calculate-bonus` | POST   | Hitung bonus member           |

Catatan
Program ini sudah memiliki deteksi loop pada struktur parent–child untuk mencegah infinite loop.
Data parent awal di-load dari MySQL sehingga langsung bisa ditampilkan di /view tanpa input manual.