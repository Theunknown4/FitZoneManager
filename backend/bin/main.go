package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Theunknown43/FitZoneManager/internal/app"
)

func main() {
	ctx := context.Background()
	application, err := app.New(ctx, "config.json")
	if err != nil {
		log.Fatal(fmt.Errorf("[ERROR] Initialising application:\n\t %w", err))
	}
	defer application.Close()
	if err := application.Run(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
