package mock

import (
	"crypto/rand"
	"fmt"
	"sync"

	"5g/models"
)

// RandomString generates a random string of a given length.
func RandomString(n int) string {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", b)[:n]
}

// ====================================================================================
// Mock Subscriptions
// ====================================================================================

// MockNefSubscriptions returns a map of mocked subscriptions.
func MockNefSubscriptions() map[string]models.NefEventExposureSubsc {
	return map[string]models.NefEventExposureSubsc{
		"nnef-sub-1": {
			// This is an example of what the data might look like
			// after fixing the models.NefEventExposureSubsc struct.
			NotifUri: "https://nef1.example.com/notify",
			NotifId:  "notif-1",
			EventsSubs: []models.NefEventSubs{
				{
					Event: "SVC_EXPERIENCE",
				},
				{
					Event: "UE_MOBILITY",
				},
			},
		},
		"nnef-sub-2": {
			NotifUri: "https://nef2.example.com/notify",
			NotifId:  "notif-2",
			EventsSubs: []models.NefEventSubs{
				{
					Event: "UE_COMM",
				},
			},
		},
	}
}

// NnefSubscriptionStore is a thread-safe store for NNEF subscriptions.
type NnefSubscriptionStore struct {
	sync.RWMutex
	Data map[string]models.NefEventExposureSubsc
}

// NewNnefSubscriptionStore creates a new instance of NnefSubscriptionStore.
func NewNnefSubscriptionStore() *NnefSubscriptionStore {
	return &NnefSubscriptionStore{
		Data: make(map[string]models.NefEventExposureSubsc),
	}
}

// PreloadNnefSubscriptions preloads the store with mock data.
func PreloadNnefSubscriptions(store *NnefSubscriptionStore) {
	store.Lock()
	defer store.Unlock()
	for id, sub := range MockNefSubscriptions() {
		store.Data[id] = sub
	}
}

