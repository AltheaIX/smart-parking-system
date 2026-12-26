package sse

import (
	"log"
	"sync"
)

type StreamHub struct {
	mu               sync.RWMutex
	clients          map[chan string]bool
	newClient        chan chan string
	disconnectClient chan chan string
	events           chan string
}

func NewStreamHub() *StreamHub {
	h := &StreamHub{
		mu:               sync.RWMutex{},
		clients:          make(map[chan string]bool),
		newClient:        make(chan chan string),
		disconnectClient: make(chan chan string),
		events:           make(chan string),
	}

	log.Println("Streamhub created")
	go h.run()
	return h
}

func (h *StreamHub) run() {
	for {
		select {
		case client := <-h.newClient:
			h.mu.Lock()
			h.clients[client] = true
			log.Println(h.clients)
			h.mu.Unlock()
		case client := <-h.disconnectClient:
			h.mu.Lock()
			delete(h.clients, client)
			log.Println(h.clients)
			h.mu.Unlock()
		case msg := <-h.events:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client <- msg:
				default:
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *StreamHub) Broadcast(msg string) {
	h.events <- msg
}
