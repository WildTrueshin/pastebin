package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

type App struct {
	storage    Storage
	bytesLimit uint
	idLen      uint
	defaultTTL time.Duration
}

func (a *App) CollectOld(duration time.Duration) {
	for {
		slog.Info("Starting check for old pastes")
		now := time.Now()
		ids := []string{}
		a.storage.mu.RLock()
		for id, paste := range a.storage.data {
			if paste.TTL < now.Sub(paste.CreatedAt) {
				ids = append(ids, id)
			}
		}
		a.storage.mu.RUnlock()
		a.storage.mu.Lock()
		for _, id := range ids {
			delete(a.storage.data, id)
		}
		a.storage.mu.Unlock()
		time.Sleep(duration)
	}
}

func (a *App) StartServer(addr string) {
	http.HandleFunc("/paste", a.HandlePaste)
	http.HandleFunc("/get", a.HandleGet)

	go a.CollectOld(time.Minute * 5)
	panic(http.ListenAndServe(addr, nil))
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Printf("Usage: %s <address>\n", args[0])
		return
	}
	app := App{
		storage: Storage{
			data: map[string]Paste{},
			mu:   &sync.RWMutex{},
		},
		bytesLimit: 700,
		idLen:      16,
		defaultTTL: time.Hour * 24,
	}

	app.StartServer(args[1])
}
