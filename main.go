package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	bootstrap.NormalizeEnvironment()
	laravel.Run(bootstrap.Options())
}
