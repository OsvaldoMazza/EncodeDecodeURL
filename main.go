package main

import (
	"MLEncodeDecodeURL/handler"
	"MLEncodeDecodeURL/helper"
	"fmt"
	"net/http"
)

func main() {
	helper.DB.Counter.Store(100000)

	http.HandleFunc("/encode", handler.Encode)
	http.HandleFunc("/me.li/", handler.Decode)
	http.HandleFunc("/delete/", handler.Delete)
	http.HandleFunc("/list", handler.List)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
