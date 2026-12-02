package main

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/routes"
)

func main() {
	infra.ConnectDB()
	r := gin.Default()
	routes.RegisterRoutes(r)

	slog.Info("✅Server is Listening on port 3000:")
	r.Run(":3000")
}