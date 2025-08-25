package main

import (
	"os"
	"route256/cart/internal/app"
)

func main() {
	a, err := app.NewApp(os.Getenv("CONFIG_FILE"))
	if err != nil {
		panic(err)
	}

	if err := a.ListenAndServe(); err != nil {
		panic(err)
	}
}
