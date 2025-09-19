package mock

import (
	"sync"
	"5g/models"
)

// ====================================================================================
// Mock EAS Subscriptions
// ====================================================================================

// EasSubscriptionStore is a thread-safe store for EAS subscriptions.
type EasSubscriptionStore struct {
	sync.RWMutex
	Data map[string]models.EasDeploySubData
}

// NewEasSubscriptionStore creates a new instance of EasSubscriptionStore.
func NewEasSubscriptionStore() *EasSubscriptionStore {
	return &EasSubscriptionStore{
		Data: make(map[string]models.EasDeploySubData),
	}
}

// MockEasSubscriptions returns a map of mocked subscriptions.
func MockEasSubscriptions() map[string]models.EasDeploySubData {
	return map[string]models.EasDeploySubData{
		"eas-sub-1": {
			EventId:      models.EasInfoChg,
			NotifId:      "notif-eas-1",
			NotifUri:     "https://eas1.example.com/notify",
			SubscriptionId: "eas-sub-1",
		},
		"eas-sub-2": {
			EventId:      models.EasInfoChg,
			NotifId:      "notif-eas-2",
			NotifUri:     "https://eas2.example.com/notify",
			SubscriptionId: "eas-sub-2",
		},
	}
}

// PreloadEasSubscriptions preloads the store with mock data.
func PreloadEasSubscriptions(store *EasSubscriptionStore) {
	store.Lock()
	defer store.Unlock()
	for id, sub := range MockEasSubscriptions() {
		store.Data[id] = sub
	}
}
