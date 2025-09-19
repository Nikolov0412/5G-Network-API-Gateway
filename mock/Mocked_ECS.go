package mock

import (
	"sync"
	"5g/models"
)

// ====================================================================================
// Mock ECS Address Subscriptions
// ====================================================================================

// EcsAddrSubscriptionStore is a thread-safe store for ECS Address subscriptions.
type EcsAddrSubscriptionStore struct {
	sync.RWMutex
	Data map[string]models.EcsAddrCfgInfoSub
}

// NewEcsAddrSubscriptionStore creates a new instance of EcsAddrSubscriptionStore.
func NewEcsAddrSubscriptionStore() *EcsAddrSubscriptionStore {
	return &EcsAddrSubscriptionStore{
		Data: make(map[string]models.EcsAddrCfgInfoSub),
	}
}

// MockEcsAddrSubscriptions returns a map of mocked subscriptions.
func MockEcsAddrSubscriptions() map[string]models.EcsAddrCfgInfoSub {
	return map[string]models.EcsAddrCfgInfoSub{
		"ecs-sub-1": {
			NotifUri:      "https://ecs1.example.com/notify",
			NotifCorrId:   "corr-ecs-123",
			Dnns:          []string{"ecs.example.com"},
			SubscriptionId: "ecs-sub-1",
		},
		"ecs-sub-2": {
			NotifUri:      "https://ecs2.example.com/notify",
			NotifCorrId:   "corr-ecs-456",
			Snssais:       []models.Snssai{{Sst: 2, Sd: "abc"}},
			SubscriptionId: "ecs-sub-2",
		},
	}
}

// PreloadEcsAddrSubscriptions preloads the store with mock data.
func PreloadEcsAddrSubscriptions(store *EcsAddrSubscriptionStore) {
	store.Lock()
	defer store.Unlock()
	for id, sub := range MockEcsAddrSubscriptions() {
		store.Data[id] = sub
	}
}
