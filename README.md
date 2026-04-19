<div align="center">

# 🛡️ Honeypot-as-a-Service (HDaaS)
**Enterprise-Grade Event-Driven Deception Platform**

![HDaaS](https://img.shields.io/badge/Security-Deception-b000ff?style=for-the-badge&logo=shield)
![Golang](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)
![Docker](https://img.shields.io/badge/Docker-Engine-2496ED?style=for-the-badge&logo=docker)
![NATS](https://img.shields.io/badge/NATS-Messaging-27AE60?style=for-the-badge&logo=nats)

HDaaS adalah *backend orchestrator* mutakhir pemenang portofolio yang memungkinkan organisasi mendeploy, mengelola, dan memantau simpul keamanan jebakan (*Honeypot*) secara instan dengan arsitektur *event-driven microservices* dan GUI *Real-Time*.

</div>

## 📌 Sekilas Tentang HDaaS
Di era keamanan siber modern, pendekatan keamanan pasif tidak lagi memadai. **Honeypot-as-a-Service (HDaaS)** dirancang khusus untuk memikat ancaman, merekam aktivitas *hacker* secara langsung, dan melacak detail mereka sebelum mereka menyentuh sistem *production* sesungguhnya.

Alih-alih menggunakan satu honeypot statis, platform ini memungkinkan Anda mendirikan belasan jebakan (*Cowrie SSH/Telnet* dan *Nginx Web Vulnerable*) secara dinamis hanya dengan satu klik melalui *Web Dashboard*, sambil melindungi mesin *Host* menggunakan standar isolasi *Docker Engine*.

---

## 🏛️ Arsitektur Infrastruktur (Tech Stack)
Proyek ini mengadopsi pola **Event-Driven Microservices** untuk skalabilitas maksimal.

1. **Fiber Orchestrator (`/cmd/server`)**: 
   Aplikasi backend berbasis Golang (`gofiber/fiber`) yang berinteraksi langsung dengan Docker Daemon via *Go Docker SDK*. Bertugas melahirkan (Deploy) dan membunuh (Delete) container honeypot, mengekstraksi raw logging, serta melayani alur WebSocket (`ws://`) untuk front-end UI.
   
2. **NATS Message Broker**: 
   Jalur komunikasi utama antar *microservice*. Begitu honeypot dipukul oleh hacker, Orchestrator mem-*publish* log kejadian super cepat (dalam ms) ke topik `honeypot.alerts` via NATS.
   
3. **Threat Intel Worker (`/cmd/worker`)**: 
   Layanan intelegensi (Worker) independen di balik layar. Ia secara proaktif *listen* ke pesan NATS, mem-*parsing* IP address si penyerang, mencatat jumlah percobaannya (*strike*), mengekstrak **Geolokasi (Geo-IP)**, hingga menyimulasikan hukuman pemblokiran.
   
4. **Interactive Dashboard (Web-UI)**: 
   Antarmuka berkonsep *Glassmorphism Dark Mode* yang disajikan secara statis dari folder `/public`. Menggunakan kombinasi murni Vanilla JS, HTML, CSS, ia langsung mencaplok arus data serangan (Threat Radar) via WebSocket untuk visualisasi instan 0-Delay.

---

## ✨ Fitur-Fitur Kunci
- 🚀 **1-Click Deception Deployment**: Pilih tipe *honeypot* dan Port yang ingin Anda jadikan umpan, klik Deploy, dan docker container berjalan secara independen.
- 📡 **Live Threat Radar Feed**: Melihat log percobaan pembobolan hacker di antarmuka web, terhubung utuh seolah-olah Anda menatap mesin servernya langsung.
- 🌍 **Intrusion GEO-Tracing**: Algoritma cerdas yang merekonstruksi *IP Address* penyerang menjadi identitas Negara/Region *(Geo-Location)* dengan tembakan integrasi API publik `ip-api.com`.
- 🔐 **Zero-Collision Security (Sandboxing)**: Mengadopsi kapabilitas injeksi *Labels* (`hdaas.honeypot=true`). Orchestrator ini dijaga secara mutlak agar tidak bisa secara tak sengaja memanipulasi, mematikan, atau melihat Docker container lain yang bukan umpan HDaaS (misal: mesin *Database* Anda yang sah).
- 🛑 **Fail2Ban Simulation**: Saat intensitas Intrusi (*Brute force password*) tercatat 3 kali berturut-turut, sistem merekam hukuman ke *Audit trail* lokal (`blocked_ips.log`) layaknya firewall canggih.

---

## 🚀 Instalasi & Cara Jalankan (Quick Start)

Metode termudah untuk menggelar seluruh platform ini dalam satu *klik* (Orchestrator + Intelligence Worker + NATS Backend) adalah menggunakan integrasi rapi **Docker Compose**.

### Persyaratan:
* *Docker Engine & docker-compose*
* Ruang kosong (Tersedia *Port* `3333` dan `4222`).

### Langkah-langkah (Docker Compose Setup):
1. Salin / Clone repositori ini.
2. Buka terminal pada root direktori:
   ```bash
   docker-compose up -d --build
   ```
3. Tunggu *Docker* selesai me-*running* jaringan *Bridge*.
4. Buka Web Browser di alamat: **`http://localhost:3333`**
5. Lakukan deployment honeypot pertama Anda lewat UI tersebut!

---

## 🛠️ Opsi Development (Native Run)
Spesifik bagi Anda yang ingin menyesuaikan UI atau mengembangkan API *Golang* secara *on-the-fly*.

```bash
# 1. Pastikan Docker menyala, lalu jalankan NATS broker secara statis
docker run -d --name hdaas-nats -p 4222:4222 -p 8222:8222 nats:latest

# 2. Re-Install dependensi Golang
go mod tidy 

# 3. Jalankan Terminal Server (REST API UI)
go run ./cmd/server/main.go

# 4. Buka Terminal Baru: Jalankan Threat Worker (Scanner)
go run ./cmd/worker/main.go
```

<div align="center">
  <br/>
  <i>Inisiatif Terakreditasi - 2026 Advanced Security Engine Portfolio 🏆</i>
</div>
