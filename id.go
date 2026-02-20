package main

import (
	"crypto/rand"
	"fmt"
)

func GetID(n uint) string {
	buf := make([]byte, n)
	rand.Read(buf)

	return fmt.Sprintf("%x", buf)
}

func (a *App) UnsafeGetID(n uint) string {
	for {
		ID := GetID(n)
		if _, ok := a.Get(ID); !ok {
			return ID
		}
	}
}
