package tracking

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// SignupRequest represents a tracked signup request in the in-memory store
type SignupRequest struct {
	ID        string    `json:"id"`
	Namespace string    `json:"namespace"`
	Timestamp time.Time `json:"timestamp"`
}

var (
	// signupStore is the in-memory map storing signup requests by UUID
	signupStore = make(map[string]*SignupRequest)
	// namespaceIndex is the in-memory map for namespace -> UUID lookups
	namespaceIndex = make(map[string]string)
	// storeMutex protects concurrent access to signupStore and namespaceIndex
	storeMutex sync.RWMutex
)

// RecordSignup generates a UUID, stores the signup metadata, and returns the UUID.
// Ensures namespace uniqueness - only one signup request per namespace is allowed.
// If a signup already exists for the namespace, returns the existing UUID.
func RecordSignup(namespace string) string {
	storeMutex.Lock()
	defer storeMutex.Unlock()

	// Check if signup already exists for this namespace
	if existingID, exists := namespaceIndex[namespace]; exists {
		return existingID
	}

	// Generate new UUID and create signup
	id := uuid.New().String()
	signup := &SignupRequest{
		ID:        id,
		Namespace: namespace,
		Timestamp: time.Now(),
	}

	signupStore[id] = signup
	namespaceIndex[namespace] = id

	return id
}

// GetSignupStatus retrieves the signup request by UUID
func GetSignupStatus(id string) (*SignupRequest, bool) {
	storeMutex.RLock()
	defer storeMutex.RUnlock()

	signup, exists := signupStore[id]
	return signup, exists
}

// GetSignupByNamespace retrieves the signup request by namespace
func GetSignupByNamespace(namespace string) (*SignupRequest, bool) {
	storeMutex.RLock()
	defer storeMutex.RUnlock()

	// Look up UUID from namespace index
	id, exists := namespaceIndex[namespace]
	if !exists {
		return nil, false
	}

	// Get signup from main store
	signup, exists := signupStore[id]
	return signup, exists
}

// ReconstructSignup creates a tracking entry from existing Kubernetes resources.
// This is used after server restart when resources exist but tracking data is lost.
// Returns the newly generated signup ID.
func ReconstructSignup(namespace string) string {
	storeMutex.Lock()
	defer storeMutex.Unlock()

	// Check if signup already exists for this namespace
	if existingID, exists := namespaceIndex[namespace]; exists {
		return existingID
	}

	// Generate new UUID for the reconstructed tracking entry
	// (old UUID is lost after restart)
	id := uuid.New().String()
	signup := &SignupRequest{
		ID:        id,
		Namespace: namespace,
		Timestamp: time.Now(), // Current timestamp when reconstructing
	}

	signupStore[id] = signup
	namespaceIndex[namespace] = id

	return id
}
