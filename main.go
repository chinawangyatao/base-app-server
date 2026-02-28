package main

import (
	_ "base-app-server/docs" // swag 生成的文档，必须 import 以注册
	"base-app-server/settings"
)

//go:generate go run github.com/swaggo/swag/cmd/swag@latest init -g main.go --parseDependency --parseInternal -o docs
//go:generate go run ./scripts/fix_docs.go

// @title           Base App API
// @version         1.0
// @description     脚手架 API 文档
// @host            localhost:8081
// @BasePath        /
// @schemes         http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	settings.Init()
}
