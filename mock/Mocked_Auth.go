package mock

import (
	"math/rand"
	"sync"
	"time"

	"5g/models"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

// ====================================================================================
// Mock UAV Auth
// ====================================================================================

// MockUAVAuthResponse generates a mock successful authentication response.
func MockUAVAuthResponse(gpsi, serviceLevelId string) models.UAVAuthResponse {
	return models.UAVAuthResponse{
		Gpsi:           gpsi,
		ServiceLevelId: serviceLevelId,
		AuthResult:     models.AuthSuccess,
		NotifyCorrId:   "corr-" + RandomString(8),
	}
}

// MockUAVAuthFailure generates a mock authentication failure response.
func MockUAVAuthFailure() models.UAVAuthFailure {
	return models.UAVAuthFailure{
		Error: models.ProblemDetails{
			Title:  "UAV Authentication Failure",
			Status: 403,
			Detail: "The provided authentication data is invalid.",
		},
		UasResourceRelease: false,
	}
}

// UavAuthStore is a thread-safe store for UAV authentication attempts.
type UavAuthStore struct {
	sync.RWMutex
	// The key could be a combination of gpsi and serviceLevelId, or a unique ID.
	Data map[string]models.UAVAuthResponse
}

// NewUavAuthStore creates a new instance of UavAuthStore.
func NewUavAuthStore() *UavAuthStore {
	return &UavAuthStore{
		Data: make(map[string]models.UAVAuthResponse),
	}
}

// PreloadUavAuth preloads the store with mock data.
func PreloadUavAuth(store *UavAuthStore) {
	// For this API, preloading isn't typical as it's a transient auth request,
	// but we'll add some to show the pattern.
	store.Lock()
	defer store.Unlock()
	store.Data["auth-1"] = MockUAVAuthResponse("gpsi-123", "level-gold")
	store.Data["auth-2"] = MockUAVAuthResponse("gpsi-456", "level-silver")
}
