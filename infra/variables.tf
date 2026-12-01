variable "project_id" {
  description = "ID do projeto GCP"
  type        = string
}

variable "region" {
  description = "Região do GCP"
  type        = string
  default     = "us-central1"
}

variable "images" {
  description = "Imagem de contêiner por serviço MCP"
  type        = map(string)
}

variable "oauth_client_id" {
  description = "Client ID OAuth do Google usado no login dos clientes MCP"
  type        = string

  validation {
    condition     = endswith(var.oauth_client_id, ".apps.googleusercontent.com")
    error_message = "oauth_client_id precisa ser um client ID OAuth do Google."
  }
}

variable "allowed_emails" {
  description = "E-mails Google autorizados a usar os servidores MCP"
  type        = list(string)
}
