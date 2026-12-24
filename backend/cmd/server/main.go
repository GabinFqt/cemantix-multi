// Command server runs Cémantix Multi.
//
//	PORT        port to listen on (default 5556)
//	STATIC_DIR  built web client (default ../web/dist)
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"cemantix/internal/game"
	"cemantix/internal/room"
	"cemantix/internal/server"
)

func main() {
	static, err := server.Static(os.DirFS(cmp.Or(os.Getenv("STATIC_DIR"), "../web/dist")))
	if err != nil {
		log.Fatalf("web client: %v", err)
	}
	model, err := game.Load()
	if err != nil {
		log.Fatalf("words: %v", err)
	}
	hub := room.NewHub(model)
	go hub.Run(nil)

	port := cmp.Or(os.Getenv("PORT"), "5556")
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           server.New(hub, static),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Cémantix Multi: http://localhost:%s", port)
	if host := server.LANAddress(); host != "" {
		log.Printf("On the local network: http://%s:%s", host, port)
	}
	log.Fatal(srv.ListenAndServe())
}
