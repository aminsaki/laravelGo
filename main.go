package main

import (
	"fmt"

	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	fmt.Println("Hello World")
	laravel.Run(bootstrap.Options())
}
