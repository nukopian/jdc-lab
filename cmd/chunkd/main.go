// Command chunkd serves the chunker on this machine (see
// internal/service): a JSON API, and pages to find any ad of a run, or
// paste a title and description, and see the ad beside its chunks.
//
//	chunkd [-run DIR] [-addr HOST:PORT] [-chunker | -classify=false | -learned=false]
//
// It listens on 127.0.0.1:8060 unless -addr says otherwise, and only
// ever on this machine, as the ads it serves aren't the lab's to publish.
// It answers only requests for this machine by name, so no web page open
// in a browser here can read them either.
// Boilerplate is what the run's boilerplate/repeated.tsv says it is, so
// run the pipeline first. Roadmap 2026-0079's sieve places the lines (see
// internal/sieve), with roadmap 2026-0040's classifier placing what it
// leaves, which needs ONNX Runtime and the exported model (docs/SETUP.md);
// -classify=false runs the sieve without it, -learned=false without the
// headings it learned from the classifier's labels (roadmap 2026-0081),
// and -chunker places the lines by the chunker, as before the sieve. Its
// pages show both.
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
	"strings"
	"time"

	"github.com/nukopian/jdc-lab/internal/classifier"
	"github.com/nukopian/jdc-lab/internal/service"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

func main() {
	log.SetFlags(0)
	run := flag.String("run", "data/runs/latest", "the run whose ads and boilerplate to serve")
	addr := flag.String("addr", "127.0.0.1:8060", "where to listen: this machine only")
	byChunker := flag.Bool("chunker", false, "place the lines by the chunker, not roadmap 2026-0079's sieve")
	classify := flag.Bool("classify", true, "have the classifier place what the sieve leaves (roadmap 2026-0040)")
	learned := flag.Bool("learned", true, "the sieve places lines under the headings it learned from the classifier first (roadmap 2026-0081)")
	flag.Parse()
	if err := local(*addr); err != nil {
		log.Fatalf("chunkd: %v", err)
	}

	start := time.Now()
	s, err := service.Load(*run)
	if err != nil {
		log.Fatalf("chunkd: %v", err)
	}
	if !*byChunker {
		learnedHeadings, err := sieve.LearnedIf(*learned, func(s string) { log.Print("chunkd: " + s) })
		if err != nil {
			log.Fatal(err)
		}
		o := sieve.Options{Learned: learnedHeadings}
		if *classify {
			c, err := classifier.Open()
			if err != nil {
				log.Fatalf("chunkd: %v; or -classify=false, without it", err)
			}
			defer c.Close()
			o.Classify = c.Ranked
		}
		s.Sieve(o)
	}
	log.Printf("chunkd: %d ads from %s in %s; on http://%s/", s.Len(), *run, time.Since(start).Round(time.Millisecond), *addr)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           localOnly(s.Handler()),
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

// localOnly passes h the requests for this machine, by the Host they ask
// for, and refuses the rest. Listening on a loopback address isn't
// enough: a web page can point a name of its own at 127.0.0.1, and the
// browser then lets it read the answers (DNS rebinding), but the Host it
// sends is still that name.
func localOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if _, _, err := net.SplitHostPort(host); err != nil {
			host = net.JoinHostPort(strings.Trim(host, "[]"), "80") // the default port goes unsaid
		}
		if err := local(host); err != nil {
			http.Error(w, "this service answers only for this machine", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}
