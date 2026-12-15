# Laporan Praktikum Modul 5 – Infrastructure as Code (IaC): Terraform & Ansible (Lab 6)

## 1. Identitas Praktikan & Arsitektur IaC
- **Nama Lengkap & NIM Praktikan:** Gede Troy Wiswama Bhareswara (`42430052`)
- **Tautan Repositori GitHub IaC:** https://github.com/troybhareswara/mk40-iac-terraform-ansible
- **Provider Cloud yang Digunakan:** Microsoft Azure (Region `indonesiacentral` / Jakarta, Availability Zone 3, VM `Standard_B2ats_v2`, Ubuntu 24.04 LTS)
- **Total Waktu Re-Provisioning (Destroy → Live):** **3 menit 31 detik** (`3:31.36`)

### Catatan Penyesuaian Provider (OCI → Microsoft Azure)
Praktikum ini menggunakan Microsoft Azure dengan pemetaan arsitektur yang setara terhadap spesifikasi modul:
- Compartment → Resource Group (`azurerm_resource_group`)
- Virtual Cloud Network (VCN) → Virtual Network (`azurerm_virtual_network`) & Subnet (`azurerm_subnet`)
- Security List (Port 22 & 8080) → Network Security Group (`azurerm_network_security_group`) + Subnet Association
- Internet Gateway & Route Table → System Route bawaan Azure
- Compute Instance → Linux VM Ubuntu 24.04 LTS (`azurerm_linux_virtual_machine`) + Public IP (`azurerm_public_ip`) + Network Interface (`azurerm_network_interface`)
- Total resource Terraform: **9 resource** (8 resource cloud Azure + 1 `local_file` untuk menghasilkan `ansible/inventory.ini` secara otomatis).

---

## 2. Analisis Konseptual Infrastructure as Code

### 2.1 Pemisahan Tanggung Jawab Terraform vs. Ansible
Dalam praktik industri DevOps, Terraform dan Ansible dipisahkan tanggung jawabnya menjadi dua fase yang saling melengkapi dibandingkan menggabungkan semuanya ke dalam satu skrip Bash imperatif:

1. **Terraform — *Infrastructure Provisioning* (Day-0 Infrastructure):**
   - Bertugas menciptakan, memperbarui, dan menghancurkan sumber daya cloud (*Resource Group*, VNet, Subnet, NSG Firewall, Public IP, NIC, dan VM) melalui API penyedia cloud secara **deklaratif**.
   - Memiliki *dependency graph* (otomatis mengetahui urutan pembuatan/penghancuran resource), pratinjau perubahan (`terraform plan`), dan manajemen *state* (`terraform.tfstate`).
2. **Ansible — *Configuration Management* (Day-1 Configuration):**
   - Bertugas mengonfigurasi isi sistem operasi di dalam VM yang sudah menyala (paket OS, akun non-root `devops_ops`, aturan UFW, instalasi Docker, build & run kontainer `campus-helpdesk-api`, hingga SSH *hardening*) secara **agentless** melalui SSH.
   - Menggunakan modul-modul deklaratif yang secara bawaan bersifat **idempoten**.
3. **Mengapa tidak cukup memakai skrip Bash imperatif?**
   - Skrip Bash menuliskan urutan instruksi prosedural (*"lakukan A, lalu B, lalu C"*) tanpa memeriksa kondisi saat ini (*current state*). Jika dijalankan ulang, perintah seperti `useradd` atau `az vm create` rentan gagal (*error*) atau menciptakan sumber daya duplikat (*configuration drift*).
   - Bash tidak memiliki fitur pratinjau (*diff/plan*) maupun mekanisme *destroy* bersih terhadap seluruh dependensi infrastruktur.

### 2.2 Mekanisme State Management (`terraform.tfstate`)
Berkas `terraform.tfstate` adalah dokumen JSON yang menjadi jembatan pemetaan antara definisi deklaratif di berkas `*.tf` dengan identitas objek nyata di cloud (misalnya ID Resource Group, NIC, Public IP, dan VM di Azure).

- **Peran saat `terraform plan` dan `apply`:** Terraform membaca konfigurasi HCL (*desired state*), menyegarkan kondisi aktual di cloud berdasarkan ID yang tercatat di `terraform.tfstate` (*current state*), lalu menghitung selisihnya secara presisi: resource mana yang perlu ditambah (`+ create`), diubah (`~ update`), atau dihapus (`- destroy`).
- **Risiko jika `terraform.tfstate` hilang:** Terraform kehilangan pelacakan atas infrastruktur yang sudah berjalan di cloud. Saat `terraform apply` dijalankan kembali, Terraform menganggap belum ada resource sama sekali sehingga mencoba membuat ulang dari nol—menyebabkan error konflik nama (*already exists*) atau menciptakan resource duplikat, sementara resource lama menjadi *orphaned* dan tetap menghabiskan kuota/kredit cloud.
- **Risiko jika diedit manual:** Kesalahan struktur JSON atau ketidakcocokan ID/atribut membuat *state* korup dan tidak sinkron dengan kondisi aktual cloud, yang berisiko memicu penghancuran atau penggantian server produksi secara tidak sengaja.
- **Aspek keamanan:** `terraform.tfstate` dapat menyimpan nilai sensitif dan metadata infrastruktur sehingga wajib dimasukkan ke `.gitignore` (pada skala tim, disimpan di *remote backend* terenkripsi seperti Azure Storage Account dengan *state locking*).

### 2.3 Pembuktian Idempotency (`changed=0`)
Sifat *idempotency* memastikan bahwa mengeksekusi playbook berkali-kali pada server target yang sama selalu menghasilkan kondisi akhir yang identik tanpa efek samping berulang. Hal ini terbukti dari hasil eksekusi pertama (`changed > 0`) dibandingkan eksekusi kedua yang menghasilkan **`changed=0, failed=0`**.

Mekanisme pemeriksaan di balik masing-masing modul Ansible:
- **`ansible.builtin.apt`:** Mengecek database paket `dpkg`/`apt` di server target; jika paket (`ufw`, `curl`, `ca-certificates`, `gnupg`, `python3-docker`) sudah terpasang, modul langsung mengembalikan status `ok`.
- **`ansible.builtin.user` & `ansible.posix.authorized_key`:** Memeriksa `/etc/passwd`, `/etc/group`, dan `~/.ssh/authorized_keys`. Jika user `devops_ops`, keanggotaan grup `sudo`/`docker`, dan kunci publik SSH Ed25519 sudah cocok, tidak ada modifikasi yang dilakukan.
- **`community.general.ufw`:** Membaca tabel aturan firewall UFW aktif; jika port `22/tcp`, `8080/tcp`, dan kebijakan `default deny incoming` sudah aktif sesuai deklarasi, statusnya `ok`.
- **`ansible.builtin.shell` dengan `creates: /usr/bin/docker`:** Walaupun memakai skrip instalasi Docker, parameter `creates` membuat Ansible melewatkan eksekusi jika biner `/usr/bin/docker` sudah ada.
- **`ansible.builtin.copy` + `community.docker.docker_image_build` + `docker_container`:** Modul `copy` membandingkan *checksum* berkas `helpdesk-app/`. Variabel `app_src.changed` bernilai `false` saat tidak ada perubahan kode, sehingga `rebuild: never` dan `recreate: false` menjaga kontainer tetap berjalan tanpa *rebuild* ulang.
- **`ansible.builtin.lineinfile` + Handler (`notify: Restart SSH Service`):** Modul `lineinfile` memeriksa apakah baris `PermitRootLogin no` dan `PasswordAuthentication no` sudah sesuai pola *regex* di `/etc/ssh/sshd_config`. Jika sudah sesuai, task berstatus `ok` sehingga **Ansible Handler tidak dipicu** dan layanan `ssh` tidak di-restart tanpa perlu.

---

## 3. Bukti Screenshot & Penjelasan (SC-01 s.d. SC-06)

### SC-01 – Provisi Infrastruktur Cloud via Terraform (`plan` & `apply`)
![SC-01 Terraform Plan & Apply](docs/screenshots/sc01-tahap1-terraform-plan-apply.png)
*Penjelasan:* Eksekusi `terraform apply -auto-approve` berhasil menciptakan 9 resource (Resource Group, VNet, Subnet, NSG port 22 & 8080, Subnet-NSG Association, Public IP, NIC, VM Ubuntu 24.04 LTS, serta berkas `ansible/inventory.ini`) secara otomatis melalui CLI tanpa menyentuh UI Portal Azure.

### SC-02 – Validasi State Terraform & Status Aktif Cloud VM
![SC-02 Cloud VM & Terraform State](docs/screenshots/sc02-tahap2-cloud-vm-state.png)
*Penjelasan:* Verifikasi `terraform state list` menampilkan seluruh 9 resource yang terkelola, selaras dengan status instansi VM `vm-mk40-42430052` yang aktif (*Running*) beserta alamat IP publiknya di Azure Portal.

### SC-03 – Uji Idempotency Ansible Playbook (Eksekusi Ke-1 vs. Ke-2)
![SC-03 Ansible Idempotency](docs/screenshots/sc03-tahap4-ansible-idempotency.png)
*Penjelasan:* Perbandingan `PLAY RECAP` menunjukkan eksekusi pertama melakukan konfigurasi awal (`ok=13, changed=9, failed=0`), sedangkan eksekusi kedua pada target yang sama menghasilkan `ok=13, changed=0, failed=0` yang membuktikan sifat idempoten.

### SC-04 – Verifikasi Layanan Publik, User Non-Root, Docker & UFW
![SC-04 Verifikasi Server Non-Root](docs/screenshots/sc04-tahap4-verify-server-nonroot.png)
*Penjelasan:* Pengujian `curl -i http://<VM_IP>:8080/` mengembalikan HTTP `200 OK` dengan identitas praktikan, serta login SSH menggunakan akun non-root `devops_ops` memverifikasi keanggotaan grup `sudo` & `docker`, kontainer `campus-helpdesk-api` berstatus *Up*, dan UFW aktif hanya pada port 22 serta 8080.

### SC-05 – Uji Siklus `terraform destroy` & Re-Provisioning
![SC-05 Terraform Destroy](docs/screenshots/sc05b-tahap5-terraform-destroy.png)
![SC-05 Re-Provisioning & Total Waktu](docs/screenshots/sc05-tahap5-destroy-reprovision.png)
*Penjelasan:* Eksekusi `terraform destroy -auto-approve` menghapus seluruh 9 resource secara bersih (`Destroy complete! Resources: 9 destroyed.`), kemudian siklus pembangunan ulang penuh (`terraform apply` + `ansible-playbook site.yml`) berhasil membangun lingkungan yang 100% identik dari nol dalam total waktu **3 menit 31 detik** (`3:31.36`).

### SC-06 – Latihan Mandiri: Custom Go API & SSH Hardening Handler
![SC-06 Mandiri SSH Hardening & API](docs/screenshots/sc06-tahap6-mandiri-ssh-hardening.png)
*Penjelasan:* Setelah mengganti kontainer demo dengan aplikasi custom `campus-helpdesk-api` (Go multi-stage *distroless* non-root) + direktori persisten `/opt/helpdesk-data` dan menambahkan SSH *hardening* (`PermitRootLogin no`, `PasswordAuthentication no`) berbasis Handler, eksekusi ulang Ansible tetap menghasilkan `changed=0, failed=0`, `sshd -T` mengonfirmasi aturan SSH aktif, dan endpoint `GET /api/incidents` merespons HTTP `200 OK` dengan JSON tiket insiden beserta identitas praktikan.

---

## 4. Tabel Logbook Verifikasi Pengujian IaC

| Kode Uji | Skenario Pengujian | Bukti Screenshot | Indikator Verifikasi | Status |
|---|---|---|---|---|
| **IAC-01** | Provisi Cloud VM, VNet, & NSG Firewall via `terraform apply` | `sc01-tahap1-terraform-plan-apply.png` | 9 resource tercipta otomatis via CLI tanpa klik UI Portal | PASS |
| **IAC-02** | Validasi State Terraform & Status Aktif Cloud VM | `sc02-tahap2-cloud-vm-state.png` | Output `terraform state list` valid & IP publik aktif | PASS |
| **IAC-03** | Uji Idempotency Ansible Playbook (Eksekusi Ke-1 vs. Ke-2) | `sc03-tahap4-ansible-idempotency.png` | Eksekusi ke-2 menghasilkan `changed=0, failed=0` | PASS |
| **IAC-04** | Konfigurasi Non-Root User, Docker Engine, & UFW | `sc04-tahap4-verify-server-nonroot.png` | User `devops_ops` dalam grup `docker` & UFW aktif port 22, 8080 | PASS |
| **IAC-05** | Uji Siklus `terraform destroy` & Re-Provisioning | `sc05-tahap5-destroy-reprovision.png` | Infrastruktur bersih saat `destroy` & terbangun identik saat `apply` (3m 31s) | PASS |
| **IAC-06** | Studi Kasus Mandiri: Custom API & SSH Hardening Handler | `sc06-tahap6-mandiri-ssh-hardening.png` | `PermitRootLogin no` aktif & endpoint `/api/incidents` merespons 200 | PASS |
