package main

import (
	"log"

	dbxpluginsdk "github.com/t8y2/dbx/plugins/sdk/go/dbx-plugin-sdk"

	"github.com/JianFeiGan/dbx-plugin-zentao/backend/internal/app"
)

func main() {
	server := dbxpluginsdk.NewServer(dbxpluginsdk.Metadata{
		ID:           "io.github.jianfeigan.zentao",
		Version:      "0.17.2",
		Capabilities: []string{"connections", "mcp"},
	}, app.New())
	if err := server.Serve(); err != nil {
		log.Fatal(err)
	}
}
