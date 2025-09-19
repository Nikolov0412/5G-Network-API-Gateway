// === File: mock/smcontext_mock.go ===
// This file contains a thread-safe in-memory store and helper functions
// for generating mock data for the SM Context service.
package mock

import (
	"sync"

	"5g/models"
)

// SmContextStore is a thread-safe in-memory store for SM Contexts.
type SmContextStore struct {
	sync.RWMutex
	Data map[string]models.SmContext
}

// NewSmContextStore creates and returns a new SmContextStore.
func NewSmContextStore() *SmContextStore {
	return &SmContextStore{
		Data: make(map[string]models.SmContext),
	}
}

// PreloadSmContexts pre-populates the store with some mock data.
func PreloadSmContexts(store *SmContextStore) {
	store.Lock()
	defer store.Unlock()

	// Add a few mock SM Contexts for testing.
	smc1 := models.SmContext{
		SmContextId:     "smc-12345",
		Dnn:             "internet",
		DlNiddEndPoint:  "https://nef.example.com/notify/1",
		NotificationUri: "https://af.example.com/notif/1",
	}
	smc2 := models.SmContext{
		SmContextId:     "smc-67890",
		Dnn:             "my-app.com",
		DlNiddEndPoint:  "https://nef.example.com/notify/2",
		NotificationUri: "https://af.example.com/notif/2",
	}

	store.Data[smc1.SmContextId] = smc1
	store.Data[smc2.SmContextId] = smc2
}
