package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed ui/*
var assets embed.FS

const servicePath = "/api/paper-stencil"
const fieldName = "source"
const replyName = "answer"

var runQuery = func(source string) string { return "Not connected" }

func makeService() http.Handler {
	mux := http.NewServeMux()
	web, err := fs.Sub(assets, "ui")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(web)))
	mux.HandleFunc(servicePath, handleCalculation)
	return mux
}

func handleCalculation(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		http.Error(w, "unsupported method", http.StatusMethodNotAllowed)
		return
	}
	source := r.URL.Query().Get(fieldName)
	result := runQuery(source)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{replyName: result})
}

// A loopback listener on an OS-assigned port makes parallel local sessions independent.
func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("http://" + ln.Addr().String())
	srv := http.Server{Handler: makeService(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.Serve(ln))
}
