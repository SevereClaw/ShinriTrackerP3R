package main

import (
	"crypto/rand"
	"image"
	"image/png"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The states of the update button. patch/theme/update.js has the same numbers.
const (
	idle int32 = iota + 1
	checking
	latest
	restartNeeded
	failed
)

var (
	status   atomic.Int32
	commands = make(chan string, 1)
)

func setStatus(value int32) { status.Store(value) }

func send(command string) bool {
	select {
	case commands <- command:
		return true
	default:
		return false
	}
}

// link returns the port and the secret key under which the button in Shinri Tracker reaches this program.
var link = sync.OnceValue(func() string {
	path := filepath.Join(home(), "link.txt")
	if saved, err := os.ReadFile(path); err == nil && strings.Contains(string(saved), "/") {
		return string(saved)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Print(err)
		return "0/" + rand.Text()
	}
	defer listener.Close()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	created := port + "/" + rand.Text()
	if err := os.WriteFile(path, []byte(created), 0o600); err != nil {
		log.Print(err)
	}
	return created
})

// serve answers every request with a picture whose width is the state.
func serve() {
	port, key, _ := strings.Cut(link(), "/")
	routes := http.NewServeMux()
	routes.HandleFunc("GET /"+key+"/{command}", func(response http.ResponseWriter, request *http.Request) {
		setThemeName(request.URL.Query().Get("theme"))
		switch request.PathValue("command") {
		case "check":
			if current := status.Load(); current != checking && current != restartNeeded && send("check") {
				setStatus(checking)
			}
		case "restart":
			if status.Load() == restartNeeded {
				send("restart")
			}
		}
		response.Header().Set("Content-Type", "image/png")
		response.Header().Set("Cache-Control", "no-store")
		png.Encode(response, image.NewGray(image.Rect(0, 0, int(status.Load()), 1)))
	})
	server := http.Server{Handler: routes, ReadHeaderTimeout: 5 * time.Second}
	// The program that this one replaces may still hold the port.
	for range 30 {
		listener, err := net.Listen("tcp", "127.0.0.1:"+port)
		if err == nil {
			log.Print(server.Serve(listener))
			return
		}
		time.Sleep(time.Second)
	}
	log.Print("the port of the button is taken")
}
