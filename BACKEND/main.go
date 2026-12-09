package main

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/routes"
)

func main() {
	infra.InitEnv()
	infra.ConnectDB()
	r := gin.Default()
	routes.RegisterRoutes(r)

	config := infra.Configurations

	slog.Info("✅Server is Listening on port 8080:")
	r.Run(fmt.Sprintf(":%s", config.Port))
}