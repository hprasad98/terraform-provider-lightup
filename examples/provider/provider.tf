terraform {
  required_providers {
    lightup = {
      source = "registry.terraform.io/hprasad98/lightup"
    }
  }
}

provider "lightup" {
  base_url      = "https://your-instance.lightup.ai"
  refresh_token = var.lightup_refresh_token
}

variable "lightup_refresh_token" {
  description = "Lightup API refresh token"
  type        = string
  sensitive   = true
}
