package mock

import (
	"sync"
	"5g/models"
)

// ====================================================================================
// Mock DNAI Mapping Subscriptions
// ====================================================================================

// DnaiMapSubscriptionStore is a thread-safe store for DNAI Mapping subscriptions.
type DnaiMapSubscriptionStore struct {
	sync.RWMutex
	Data map[string]models.DnaiMapSub
}

// NewDnaiMapSubscriptionStore creates a new instance of DnaiMapSubscriptionStore.
func NewDnaiMapSubscriptionStore() *DnaiMapSubscriptionStore {
	return &DnaiMapSubscriptionStore{
		Data: make(map[string]models.DnaiMapSub),
	}
}

// MockDnaiMapSubscriptions returns a map of mocked subscriptions.
func MockDnaiMapSubscriptions() map[string]models.DnaiMapSub {
	return map[string]models.DnaiMapSub{
		"dnai-sub-1": {
			NotifUri:       "https://dnai1.example.com/notify",
			NotifCorrId:    "corr-dnai-123",
			Suci:           "suci-123",
			Dnai:           "dnai-west",
			SubscriptionId: "dnai-sub-1",
		},
		"dnai-sub-2": {
			NotifUri:       "https://dnai2.example.com/notify",
			NotifCorrId:    "corr-dnai-456",
			Suci:           "suci-456",
			Dnai:           "dnai-east",
			SubscriptionId: "dnai-sub-2",
		},
	}
}

// PreloadDnaiMapSubscriptions preloads the store with mock data.
func PreloadDnaiMapSubscriptions(store *DnaiMapSubscriptionStore) {
	store.Lock()
	defer store.Unlock()
	for id, sub := range MockDnaiMapSubscriptions() {
		store.Data[id] = sub
	}
}
