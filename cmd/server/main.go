package main

import (
	"log"
	"net/http"

	"upgrade-lan/internal/config"
	"upgrade-lan/internal/room"
	"upgrade-lan/internal/ws"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	hub := ws.NewHub()
	go hub.Run()

	rm := room.NewManager(room.BotConfig{
		ActionDelay: cfg.Bot.ActionDelay.Duration(),
	})

	wsCfg := ws.WebSocketConfig{
		ReadDeadline:  cfg.WebSocket.ReadDeadline.Duration(),
		WriteDeadline: cfg.WebSocket.WriteDeadline.Duration(),
		PingInterval:  cfg.WebSocket.PingInterval.Duration(),
	}

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWS(hub, rm, wsCfg, w, r)
	})

	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("server listening on", cfg.Server.Addr)
	log.Fatal(http.ListenAndServe(cfg.Server.Addr, nil))
}
