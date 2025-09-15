package main

import (
	"log"

	"github.com/BarneyLYO/go-order-exp/common/config"
	"github.com/spf13/viper"
)

func init() {
	if err := config.NewViperConfig(); err != nil {
		log.Fatal(err)
	}
	log.Println("config loaded")
}

func main() {
	log.Printf("%v", viper.Get("order"))
}
