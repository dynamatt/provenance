// Command testtsa is a timestamp authority for scripts/acceptance.sh and for
// trying sign without the network: it has made its own root certificate a
// moment ago, so what it dates proves nothing.
//
//	go run ./tools/testtsa -root root.pem -url url.txt
//
// It writes its root certificate and its address, then answers until it is
// stopped.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/dynamatt/provenance/internal/timestamp/timestamptest"
)

func main() {
	root := flag.String("root", "", "write the root certificate to this `file`, in PEM")
	url := flag.String("url", "", "write the address to this `file`, once it answers")
	flag.Parse()
	if err := run(*root, *url); err != nil {
		log.Fatal(err)
	}
}

func run(root, url string) error {
	a, err := timestamptest.New()
	if err != nil {
		return err
	}
	if err := os.WriteFile(root, []byte(a.PEM), 0o644); err != nil {
		return err
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	if err := os.WriteFile(url, []byte(fmt.Sprintf("http://%s\n", l.Addr())), 0o644); err != nil {
		return err
	}
	return http.Serve(l, a)
}
