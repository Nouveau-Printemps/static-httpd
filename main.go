package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"log/syslog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pires/go-proxyproto"
)

var (
	proxyProto   bool
	useSyslog    bool
	address      = ":8000"
	notFoundFile string
	ttl          uint = 24
)

func init() {
	flag.BoolVar(&proxyProto, "proxy-proto", proxyProto, "enable HAProxy protocol")
	flag.BoolVar(&useSyslog, "syslog", proxyProto, "log to syslog instead of stderr")
	flag.StringVar(&address, "address", address, "address to listen to")
	flag.StringVar(&notFoundFile, "not-found-path", notFoundFile, "path to use when a 404 is returned is not found")
	flag.UintVar(&ttl, "ttl", ttl, "set the TTL of the cache in hours")
}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) != 1 {
		println("Invalid usage.")
		println("static-httpd [-syslog] [-proxy-proto] [-address <address>] <path>")
		os.Exit(1)
	}
	var err error
	lg := log.Default()
	if useSyslog {
		lg, err = syslog.NewLogger(syslog.LOG_USER|syslog.LOG_INFO, 0)
		if err != nil {
			critical(err)
		}
	}
	path := args[0]
	lg.Println("starting...")
	ctx, cancel := signal.NotifyContext(
		context.Background(), os.Kill, os.Interrupt, syscall.SIGTERM,
	)
	defer cancel()
	err = os.Chdir(path)
	if err != nil {
		critical(err)
	}
	r, err := os.OpenRoot(path)
	if err != nil {
		critical(err)
	}
	network := "tcp"
	if strings.HasPrefix(address, "/") {
		network = "unix"
	}
	l, err := new(net.ListenConfig).Listen(ctx, network, address)
	if err != nil {
		critical(err)
	}
	defer l.Close()
	if proxyProto {
		l = &proxyproto.Listener{Listener: l}
	}
	errc := make(chan error)
	go func() {
		errc <- http.Serve(l, &FileServer{
			root:  r,
			cache: make(map[string]*cachedContent),
			log:   lg,
			max:   5,
		})
	}()
	lg.Println("started")
	select {
	case <-ctx.Done():
	case err = <-errc:
		critical(err)
	}
	lg.Println("stopped")
}

func critical(err error) {
	if !useSyslog {
		panic(err)
	}
	w, e := syslog.New(syslog.LOG_USER, "static-httpd")
	if e != nil {
		panic(errors.Join(err, e))
	}
	w.Crit(err.Error())
	w.Close()
	os.Exit(2)
}
