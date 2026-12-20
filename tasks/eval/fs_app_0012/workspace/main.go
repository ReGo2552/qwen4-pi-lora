package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed static/*
var content embed.FS

func Routes() http.Handler {
	mux := http.NewServeMux()
	register(mux)
	assets, err := fs.Sub(content, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(assets)))
	return mux
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("Open http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, Routes()))
}
