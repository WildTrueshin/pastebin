package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func (a *App) HandlePaste(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Fprintf(w, "Error occured while reading request")
		return
	}

	id := a.UnsafeGetID(8)
	a.Set(Paste{
		ID:        id,
		data:      string(data),
		CreatedAt: time.Now(),
		TTL:       time.Second * 100,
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
