# Laporan Praktikum Modul 5 – Infrastructure as Code (IaC): Terraform & Ansible (Lab 6)

## 1. Identitas Praktikan & Arsitektur IaC
- **Nama Lengkap & NIM Praktikan:** Gede Troy Wiswama Bhareswara (42430052)
- **Tautan Repositori GitHub IaC:** `https://github.com/<username>/mk40-iac-terraform-ansible`
- **Provider Cloud yang Digunakan:** Microsoft Azure (Region `indonesiacentral` / Jakarta, Availability Zone 3, VM `Standard_B2ats_v2`, Ubuntu 24.04 LTS)
- **Total Waktu Re-Provisioning (Destroy → Live):** `[Isi setelah Tahap 5]`

### Catatan Penyesuaian Provider (OCI → Microsoft Azure)
Praktikum ini menggunakan Microsoft Azure dengan pemetaan arsitektur yang setara terhadap spesifikasi modul:
- Compartment → Resource Group (`azurerm_resource_group`)
- Virtual Cloud Network (VCN) → Virtual Network (`azurerm_virtual_network`)
- Security List (Port 22 & 8080) → Network Security Group (`azurerm_network_security_group`) + Subnet Association
- Internet Gateway & Route Table → System Route bawaan Azure
- Compute Instance → Linux VM Ubuntu 24.04 LTS (`azurerm_linux_virtual_machine`) + Public IP + NIC
- Total resource Terraform: **9 resource** (8 resource cloud Azure + 1 `local_file` untuk `ansible/inventory.ini`).

---

## 2. Analisis Konseptual Infrastructure as Code

### 2.1 Pemisahan Tanggung Jawab Terraform vs. Ansible
`[Lengkapi analisis pemisahan Day-0 Provisioning (Terraform) vs Day-1 Configuration Management (Ansible) dibandingkan skrip Bash imperatif]`

### 2.2 Mekanisme State Management (`terraform.tfstate`)
`[Lengkapi penjelasan fungsi terraform.tfstate, perbandingan saat terraform plan, serta risiko jika hilang atau diedit manual]`

### 2.3 Pembuktian Idempotency (`changed=0`)
`[Lengkapi penjelasan bagaimana modul Ansible (apt, user, ufw, lineinfile, docker_image_build, handler) memeriksa kondisi target sehingga eksekusi ulang menghasilkan changed=0]`

---

## 3. Bukti Screenshot & Penjelasan (SC-01 s.d. SC-06)

### SC-01 – Provisi Infrastruktur Cloud via Terraform (`plan` & `apply`)
![SC-01 Terraform Plan & Apply](docs/screenshots/sc01-tahap1-terraform-plan-apply.png)

### SC-02 – Validasi State Terraform & Status Aktif Cloud VM
![SC-02 Cloud VM & Terraform State](docs/screenshots/sc02-tahap2-cloud-vm-state.png)

### SC-03 – Uji Idempotency Ansible Playbook (Eksekusi Ke-1 vs. Ke-2)
![SC-03 Ansible Idempotency](docs/screenshots/sc03-tahap4-ansible-idempotency.png)

### SC-04 – Verifikasi Layanan Publik, User Non-Root, Docker & UFW
![SC-04 Verifikasi Server Non-Root](docs/screenshots/sc04-tahap4-verify-server-nonroot.png)

### SC-05 – Uji Siklus `terraform destroy` & Re-Provisioning
![SC-05 Destroy & Re-Provision](docs/screenshots/sc05-tahap5-destroy-reprovision.png)

### SC-06 – Latihan Mandiri: Custom Go API & SSH Hardening Handler
![SC-06 Mandiri SSH Hardening & API](docs/screenshots/sc06-tahap6-mandiri-ssh-hardening.png)

---

## 4. Tabel Logbook Verifikasi Pengujian IaC

| Kode Uji | Skenario Pengujian | Bukti Screenshot | Indikator Verifikasi | Status |
|---|---|---|---|---|
| **IAC-01** | Provisi Cloud VM, VNet, & NSG Firewall via `terraform apply` | `sc01-tahap1-terraform-plan-apply.png` | 9 resource tercipta otomatis via CLI tanpa klik UI Portal | PASS |
| **IAC-02** | Validasi State Terraform & Status Aktif Cloud VM | `sc02-tahap2-cloud-vm-state.png` | Output `terraform state list` valid & IP publik aktif | PASS |
| **IAC-03** | Uji Idempotency Ansible Playbook (Eksekusi Ke-1 vs. Ke-2) | `sc03-tahap4-ansible-idempotency.png` | Eksekusi ke-2 menghasilkan `changed=0, failed=0` | PASS |
| **IAC-04** | Konfigurasi Non-Root User, Docker Engine, & UFW | `sc04-tahap4-verify-server-nonroot.png` | User `devops_ops` dalam grup `docker` & UFW aktif port 22, 8080 | PASS |
| **IAC-05** | Uji Siklus `terraform destroy` & Re-Provisioning | `sc05-tahap5-destroy-reprovision.png` | Infrastruktur bersih saat `destroy` & terbangun identik saat `apply` | PASS |
| **IAC-06** | Studi Kasus Mandiri: Custom API & SSH Hardening Handler | `sc06-tahap6-mandiri-ssh-hardening.png` | `PermitRootLogin no` aktif & endpoint `/api/incidents` merespons 200 | PASS |
