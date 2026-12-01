package main

import (
	"net/http"
	"os"
	"time"

	"github.com/BrunoPolaski/registration-validation/internal/infra/thirdparty/logger"
	internal_mcp "github.com/BrunoPolaski/registration-validation/internal/interfaces/mcp"
	"github.com/BrunoPolaski/registration-validation/internal/interfaces/mcp/tools"
	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/server"
	"go.uber.org/zap"
)

// @title Registration Validation MCP Server
// @version 1.0
// @description This is the API documentation for the Registration Validation MCP Server.
//
// license.name MIT
// @host localhost:8080
//
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name x-api-key
//
// @securityDefinitions.basic BasicAuth
//
// @securitydefinitions.apiKey CookieAuth
// @in cookie
// @name Sid
func main() {
	logger.Init()

	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		logger.Error("Error loading location", err)
	}
	time.Local = location

	if os.Getenv("ENV") == "local" {
		err = godotenv.Overload(".env")
		if err != nil {
			logger.Error("Error loading .env file", err)
		}
	}

	port := os.Getenv("MCP_PORT")
	if port == "" {
		port = "8080"
	}

	mcpServer := internal_mcp.InitMCPServer()
	httpServer := server.NewStreamableHTTPServer(
		mcpServer,
		server.WithHeartbeatInterval(30*time.Second),
		server.WithHTTPContextFunc(tools.WithRunID),
	)

	logger.Info("Starting MCP server",
		zap.String("addr", ":"+port),
		zap.String("endpoint", "/mcp"),
	)

	var handler http.Handler = httpServer
	if clientID := os.Getenv("OAUTH_CLIENT_ID"); clientID != "" {
		handler = newGoogleAuth(clientID, os.Getenv("ALLOWED_EMAILS")).wrap(httpServer)
	} else if os.Getenv("K_SERVICE") != "" {
		logger.Error("OAUTH_CLIENT_ID is required on Cloud Run", nil)
		os.Exit(1)
	}

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		logger.Error("MCP server stopped", err)
	}
}
