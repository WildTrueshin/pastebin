package main

import (
	"strings"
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
	IDLen      uint
	defaultTTL time.Duration
}

func (a *App) CollectOld(duration time.Duration) {
	for {
		beg := time.Now()
		IDs := []string{}
		a.storage.mu.RLock()
		for ID, paste := range a.storage.data {
			if paste.TTL < beg.Sub(paste.CreatedAt) {
				IDs = append(IDs, ID)
			}
		}
		end := time.Now()
		slog.Info(fmt.Sprint("Check for old pastes takes:", end.Sub(beg)))
		a.storage.mu.RUnlock()

		a.storage.mu.Lock()
		for _, ID := range IDs {
			delete(a.storage.data, ID)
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
	if len(args) < 3 {
		fmt.Printf("Usage: %s [client|server] <address>\n", args[0])
		return
	}
	switch strings.ToLower(args[1]) {
	case "server":
		{
			app := &App{
				storage: Storage{
					data: map[string]Paste{},
					mu:   &sync.RWMutex{},
				},
				bytesLimit: 700,
				IDLen:      16,
				defaultTTL: time.Hour * 24,
			}

			app.StartServer(args[2])

		}
	case "client":
		client := Client{}
		client.RunClient(args[2])
	default:
		fmt.Println("Unknown option:", args[1])
	}
}
