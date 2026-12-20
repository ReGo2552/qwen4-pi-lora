package main

import (
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
)

//go:embed static/*
var content embed.FS

func Routes() http.Handler {
	m := http.NewServeMux()
	newBoard().routes(m)
	assets, err := fs.Sub(content, "static")
	if err != nil {
		panic(err)
	}
	m.Handle("/", http.FileServer(http.FS(assets)))
	return m
}
func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Print("listening ", ln.Addr())
	log.Fatal(http.Serve(ln, Routes()))
}
