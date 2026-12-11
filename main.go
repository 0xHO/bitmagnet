package main

import (
	"github.com/0xHO/dhtcrawler/internal/app"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	app.New().Run()
}
