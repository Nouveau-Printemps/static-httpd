package main

import (
	"context"
	"flag"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pires/go-proxyproto"
)

var (
	proxyProto bool
	address    = ":8000"
)

func init() {
	flag.BoolVar(&proxyProto, "proxy-proto", proxyProto, "enable HAProxy protocol")
	flag.StringVar(&address, "address", address, "address to listen to")
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) != 1 {
		println("Invalid usage.")
		println("static-httpd [-proxy-proto] [-address <address>] <path>")
		os.Exit(1)
	}
	path := args[0]
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Kill, os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()
	network := "tcp"
	if strings.HasPrefix(address, "/") {
		network = "unix"
	}
	l, err := new(net.ListenConfig).Listen(ctx, network, address)
	if err != nil {
		panic(err)
	}
	if proxyProto {
		l = &proxyproto.Listener{Listener: l}
	}
	errc := make(chan error)
	go func() {
		errc <- http.Serve(l, http.FileServer(http.Dir(path)))
	}()
	select {
	case <-ctx.Done():
	case err = <-errc:
		panic(err)
	}
}
