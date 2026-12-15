variable "subscription_id" {
  description = "Azure Subscription ID (dari: az account show --query id -o tsv)"
  type        = string
}

variable "location" {
  description = "Region Azure"
  type        = string
  default     = "indonesiacentral"
}

variable "student_identifier" {
  description = "NIM atau Kode Kelompok untuk penamaan unik resource (huruf kecil/angka)"
  type        = string
}

variable "vm_size" {
  description = "Ukuran VM (B2ats_v2 = 2 vCPU, 1 GB RAM)"
  type        = string
  default     = "Standard_B2ats_v2"
}

variable "vm_zone" {
  description = "Availability Zone yang tersedia di subscription (indonesiacentral: zone 3)"
  type        = string
  default     = "3"
}

variable "admin_username" {
  description = "User SSH awal di VM"
  type        = string
  default     = "azureuser"
}

variable "ssh_public_key_path" {
  type    = string
  default = "~/.ssh/mk40_iac_key.pub"
}
