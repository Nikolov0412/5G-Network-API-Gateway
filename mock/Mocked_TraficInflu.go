package mock

import (
	"5g/common_data"
	"5g/models"
	"sync"
)

// TrafficInfluSubscriptionStore holds a concurrent-safe, in-memory store for Traffic Influence subscriptions.
type TrafficInfluSubscriptionStore struct {
	sync.RWMutex
	Data map[string]models.TrafficInfluDataSub
}

// NewTrafficInfluSubscriptionStore initializes and returns a new TrafficInfluSubscriptionStore.
func NewTrafficInfluSubscriptionStore() *TrafficInfluSubscriptionStore {
	return &TrafficInfluSubscriptionStore{
		Data: make(map[string]models.TrafficInfluDataSub),
	}
}

// PreloadTrafficInfluSubscriptions populates the provided store with some mock data for testing.
func PreloadTrafficInfluSubscriptions(s *TrafficInfluSubscriptionStore) {
	s.Lock()
	defer s.Unlock()

	// Define some mock data instances for the new fields
	afAppId1 := "af-app-123"
	snssai1 := common_data.Snssai{Sst: 1}
	dnn1 := common_data.Dnn("internet")
	appReloc1 := true

	afAppId2 := "af-app-456"

	// Define some mock subscriptions to start with
	s.Data["traffic-influ-sub-1"] = models.TrafficInfluDataSub{
		SubscriptionId: "traffic-influ-sub-1",

		NotifUri: "http://example.com/notifications/traffic-influ-sub-1",
		ImmReports: []models.TrafficInfluData{
			{
				AfAppId:  &afAppId1,
				Snssai:   &snssai1,
				AppReloc: &appReloc1,
			},
			{
				Dnn: &dnn1,
			},
		},
	}

	s.Data["traffic-influ-sub-2"] = models.TrafficInfluDataSub{
		SubscriptionId: "traffic-influ-sub-2",
		NotifUri:       "http://example.com/notifications/traffic-influ-sub-2",
		ImmReports:     []models.TrafficInfluData{},
	}

	s.Data["traffic-influ-sub-3"] = models.TrafficInfluDataSub{
		SubscriptionId: "traffic-influ-sub-3",

		NotifUri: "http://example.com/notifications/traffic-influ-sub-3",
		ImmReports: []models.TrafficInfluData{
			{
				AfAppId: &afAppId2,
			},
		},
	}
}
