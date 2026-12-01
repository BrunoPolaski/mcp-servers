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

variable "client_impersonators" {
  description = "Membros autorizados a emitir tokens do mcp-client (ex.: user:fulano@exemplo.com)"
  type        = list(string)
  default     = []
}
