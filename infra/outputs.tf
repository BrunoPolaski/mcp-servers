output "service_urls" {
  description = "URL pública de cada servidor MCP no Cloud Run"
  value       = { for k, s in google_cloud_run_v2_service.mcp : k => s.uri }
}

output "artifact_registry_repos" {
  description = "Endereço do repositório de imagens de cada servidor MCP"
  value = {
    for k in local.mcp_services : k => "${var.region}-docker.pkg.dev/${var.project_id}/${k}/${k}"
  }
}

output "mcp_client_service_account" {
  description = "Service account autorizada a invocar os servidores MCP"
  value       = google_service_account.mcp_client.email
}

output "sql_connection_name" {
  description = "Instância Cloud SQL usada pelos servidores MCP"
  value       = google_sql_database_instance.postgres.connection_name
}
