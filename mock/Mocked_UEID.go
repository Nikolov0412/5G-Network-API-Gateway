package mock

import (
	"sync"
)

// ====================================================================================
// Mock UE ID Data
// ====================================================================================

// UeIdStore is a thread-safe store for UE IDs.
type UeIdStore struct {
	sync.RWMutex
	// The key is the GPSI, the value is the SUPI.
	Data map[string]string
}

// NewUeIdStore creates a new instance of UeIdStore.
func NewUeIdStore() *UeIdStore {
	return &UeIdStore{
		Data: make(map[string]string),
	}
}

// MockUeIdData returns a map of mocked UE ID data.
func MockUeIdData() map[string]string {
	return map[string]string{
		"gpsi-1111": "supi-aaaa",
		"gpsi-2222": "supi-bbbb",
		"gpsi-3333": "supi-cccc",
	}
}

// PreloadUeIdData preloads the store with mock data.
func PreloadUeIdData(store *UeIdStore) {
	store.Lock()
	defer store.Unlock()
	for gpsi, supi := range MockUeIdData() {
		store.Data[gpsi] = supi
	}
}
