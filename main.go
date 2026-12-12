// Command learn-go builds the course and serves it on this computer:
//
//	go run .          build the site, serve it, and open it in the browser
//	go run . build    build the site into dist, ready for GitHub Pages
package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
)

const address = "127.0.0.1:8127"

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if err := build("dist"); err != nil {
		return err
	}

	if len(args) == 0 {
		return serve("dist")
	}
	if args[0] != "build" {
		return fmt.Errorf("unknown command %q: use build, or nothing to serve the course", args[0])
	}

	return nil
}

func serve(dir string) error {
	url := "http://" + address

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return errors.Join(fmt.Errorf("the course may already be open at %s", url), err)
	}

	fmt.Printf("\nLearn Go is ready at %s\nPress Ctrl+C to stop.\n", url)
	open(url)

	files := http.FileServer(http.Dir(dir))

	return http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A rebuilt lesson should show up on the next refresh.
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}))
}

// open shows url in the default browser. The address is already printed, so
// a computer without a browser only misses the convenience.
func open(url string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	default:
		_ = exec.Command("xdg-open", url).Start()
	}
}
