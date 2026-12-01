resource "google_sql_database_instance" "postgres" {
  name             = "mcp-postgres"
  database_version = "POSTGRES_16"
  region           = var.region

  settings {
    edition = "ENTERPRISE"
    tier    = "db-f1-micro"

    ip_configuration {
      ipv4_enabled = true
    }
  }

  depends_on = [google_project_service.services]
}

resource "google_sql_database" "mcp" {
  for_each = local.mcp_services

  name     = trimsuffix(each.key, "-mcp")
  instance = google_sql_database_instance.postgres.name
}

resource "random_password" "db" {
  length  = 32
  special = false
}

resource "google_sql_user" "mcp" {
  name     = "mcp"
  instance = google_sql_database_instance.postgres.name
  password = random_password.db.result
}

locals {
  database_urls = {
    for k in local.mcp_services :
    k => "postgres://${google_sql_user.mcp.name}:${random_password.db.result}@/${google_sql_database.mcp[k].name}?host=/cloudsql/${google_sql_database_instance.postgres.connection_name}"
  }
}
