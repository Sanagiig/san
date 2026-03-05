package main

import (
	"errors"
	"fmt"
	"san"
)

var ErrNotFound = errors.New("not found")

func main() {
	e := san.New()
	e.GET("/ok", func(ctx *san.Context) {
		ctx.JSON(200, san.H{
			"Data": "ok",
		})
	})

	fmt.Println("listening on localhost:8000")
	err := e.Run("localhost:8000")
	if err != nil {
		panic(err)
	}
}
