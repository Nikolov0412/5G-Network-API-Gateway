package mock

import (
	"sync"
	"time"

	"5g/models" // Use the correct import path for your project
)

// PfdDataStore is a thread-safe store for PFD data.
type PfdDataStore struct {
	sync.RWMutex
	// Key: ApplicationId, Value: PfdDataForApp
	Data map[string]models.PfdDataForApp
}

// NewPfdDataStore creates a new instance of PfdDataStore.
func NewPfdDataStore() *PfdDataStore {
	return &PfdDataStore{
		Data: make(map[string]models.PfdDataForApp),
	}
}

// PreloadPfdData populates the PfdDataStore with mock data.
func PreloadPfdData(store *PfdDataStore) {
	store.Lock()
	defer store.Unlock()

	pfd1 := models.PfdContent{
		PfdID:            "pfd-1-app-1",
		FlowDescriptions: []string{"permit out ip from any to assigned"},
		Urls:             []string{"https://app1.example.com"},
	}

	pfd2 := models.PfdContent{
		PfdID:            "pfd-2-app-1",
		FlowDescriptions: []string{"permit out ip from any to 192.168.1.1/32"},
		DomainNames:      []string{"app1.example.net"},
	}

	store.Data["app-1"] = models.PfdDataForApp{
		ApplicationID: "app-1",
		Pfds:          []models.PfdContent{pfd1, pfd2},
		PfdTimestamp:  time.Now(),
		PartialFlag:   false,
	}

	store.Data["app-2"] = models.PfdDataForApp{
		ApplicationID: "app-2",
		Pfds: []models.PfdContent{
			{
				PfdID:        "pfd-1-app-2",
				Urls:         []string{"https://app2.example.com"},
				DomainNames:  []string{"app2.example.net"},
				DnProtocol:   "DNS_QNAME",
			},
		},
		PfdTimestamp: time.Now(),
		PartialFlag: true,
	}
}

// PfdSubscriptionStore is a thread-safe store for PFD subscriptions.
type PfdSubscriptionStore struct {
	sync.RWMutex
	// Key: SubscriptionId, Value: PfdSubscription
	Data map[string]models.PfdSubscription
}

// NewPfdSubscriptionStore creates a new instance of PfdSubscriptionStore.
func NewPfdSubscriptionStore() *PfdSubscriptionStore {
	return &PfdSubscriptionStore{
		Data: make(map[string]models.PfdSubscription),
	}
}

// PreloadPfdSubscriptions populates the PfdSubscriptionStore with mock data.
func PreloadPfdSubscriptions(store *PfdSubscriptionStore) {
	store.Lock()
	defer store.Unlock()

	store.Data["sub-1"] = models.PfdSubscription{
		ApplicationIds: []string{"app-1"},
		NotifyUri:      "https://pfd-listener.example.com/notify",
		SupportedFeatures: "v1.0.0",
		SubscriptionId: "sub-1",
	}

	store.Data["sub-2"] = models.PfdSubscription{
		ApplicationIds: []string{"app-2"},
		NotifyUri: "https://another-listener.example.com/notify",
		SupportedFeatures: "v1.0.0",
		SubscriptionId: "sub-2",
	}
}
