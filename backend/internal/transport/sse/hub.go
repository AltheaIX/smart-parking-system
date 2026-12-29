package sse

import (
	"backend/internal/domain"
	"backend/internal/service"
	"log"
	"sync"
)

type StreamHub struct {
	snapshotSvc *service.SnapshotService

	mu               sync.RWMutex
	clients          map[chan domain.Message]bool
	newClient        chan chan domain.Message
	disconnectClient chan chan domain.Message
	events           chan domain.Message
}

func NewStreamHub(snapshotSvc *service.SnapshotService) *StreamHub {
	h := &StreamHub{
		snapshotSvc:      snapshotSvc,
		mu:               sync.RWMutex{},
		clients:          make(map[chan domain.Message]bool),
		newClient:        make(chan chan domain.Message),
		disconnectClient: make(chan chan domain.Message),
		events:           make(chan domain.Message),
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
			log.Println(len(h.clients), h.clients)
			h.mu.Unlock()
		case client := <-h.disconnectClient:
			h.mu.Lock()
			delete(h.clients, client)
			close(client)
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

func (h *StreamHub) Broadcast(msg domain.Message) {
	h.events <- msg
}
