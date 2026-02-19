package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

func (a *App) HandlePaste(w http.ResponseWriter, r *http.Request) {
	data := make([]byte, a.bytesLimit)
	n, err := r.Body.Read(data)
	if err != nil && err != io.EOF {
		slog.Error(fmt.Sprint(n, err))
		fmt.Fprintf(w, "Error occured while reading request")
		return
	}

	id := a.UnsafeGetID(a.idLen >> 1)
	a.Set(Paste{
		ID:        id,
		data:      string(data[:n]),
		CreatedAt: time.Now(),
		TTL:       a.defaultTTL,
	})

	fmt.Fprint(w, id)

}

func (a *App) HandleGet(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		fmt.Fprint(w, "Argument 'id' must be provided")
		return
	}
	paste, ok := a.Get(id)
	if !ok {
		fmt.Fprint(w, "Invalid 'id'")
		return
	}

	fmt.Fprint(w, paste.data)
}
