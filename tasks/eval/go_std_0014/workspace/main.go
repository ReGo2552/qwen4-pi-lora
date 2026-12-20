package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

// serve runs a local demo with the same handler used by library clients.
func serve(args []string) error {
	f := flag.NewFlagSet("shippingform", flag.ContinueOnError)
	port := f.Int("port", 8080, "local server port")
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || *port < 0 || *port > 65535 {
		return fmt.Errorf("invalid port or extra arguments")
	}
	listener, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if e != nil {
		return e
	}
	defer listener.Close()
	fmt.Fprintln(os.Stderr, "serving on", listener.Addr())
	s := http.Server{Handler: NewHandler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	e = s.Serve(listener)
	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}
func main() {
	if e := serve(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
