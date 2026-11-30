// Command chunkd serves the chunker on this machine (see
// internal/service): a JSON API, and pages to find any ad of a run, or
// paste a title and description, and see the ad beside its chunks.
//
//	chunkd [-run DIR] [-addr HOST:PORT]
//
// It listens on 127.0.0.1:8060 unless -addr says otherwise, and only
// ever on this machine, as the ads it serves aren't the lab's to publish.
// Boilerplate is what the run's boilerplate/repeated.tsv says it is, so
// run the pipeline first.
//
// From the lab's folder:
//
//	go run ./cmd/chunkd
//
// then open http://127.0.0.1:8060/, or ask the API:
//
//	curl 'http://127.0.0.1:8060/api/ads?q=driver+leeds'
//	curl http://127.0.0.1:8060/api/ads/225682916
//	curl -d '{"title": "Chef", "description": "We cook for 200 covers."}' http://127.0.0.1:8060/api/chunk
package main

import (
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/nukopian/jdc-lab/internal/service"
)

func main() {
	log.SetFlags(0)
	run := flag.String("run", "data/runs/latest", "the run whose ads and boilerplate to serve")
	addr := flag.String("addr", "127.0.0.1:8060", "where to listen: this machine only")
	flag.Parse()
	if err := local(*addr); err != nil {
		log.Fatalf("chunkd: %v", err)
	}

	start := time.Now()
	s, err := service.Load(*run)
	if err != nil {
		log.Fatalf("chunkd: %v", err)
	}
	log.Printf("chunkd: %d ads from %s in %s; on http://%s/", s.Len(), *run, time.Since(start).Round(time.Millisecond), *addr)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

// local returns an error unless addr is on this machine: localhost, or a
// loopback address.
func local(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return errors.New(addr + ": listens on this machine only (127.0.0.1, ::1 or localhost)")
}
