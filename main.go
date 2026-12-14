package main

import (
	"simpletax/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	app.Start()
}
