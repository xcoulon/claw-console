package tracking

import (
	"testing"
)

func TestRecordSignup(t *testing.T) {
	// Reset stores before each test
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	tests := []struct {
		name      string
		namespace string
		wantID    string // empty means we just check it's not empty
	}{
		{
			name:      "record new signup",
			namespace: "test-ns-1",
		},
		{
			name:      "record signup in different namespace",
			namespace: "test-ns-2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := RecordSignup(tt.namespace)
			if id == "" {
				t.Error("RecordSignup() returned empty ID")
			}

			// Verify signup is in store
			signup, exists := signupStore[id]
			if !exists {
				t.Error("Signup not found in store")
			}
			if signup.Namespace != tt.namespace {
				t.Errorf("Signup namespace = %v, want %v", signup.Namespace, tt.namespace)
			}

			// Verify namespace index is updated
			indexedID, exists := namespaceIndex[tt.namespace]
			if !exists {
				t.Error("Namespace not found in index")
			}
			if indexedID != id {
				t.Errorf("Namespace index points to %v, want %v", indexedID, id)
			}
		})
	}
}

func TestRecordSignup_IdempotentForSameNamespace(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	namespace := "test-ns"

	// First call should create a new signup
	id1 := RecordSignup(namespace)
	if id1 == "" {
		t.Fatal("First RecordSignup() returned empty ID")
	}

	// Second call with same namespace should return same ID
	id2 := RecordSignup(namespace)
	if id2 != id1 {
		t.Errorf("Second RecordSignup() = %v, want %v (same ID)", id2, id1)
	}

	// Should only have one entry in store
	if len(signupStore) != 1 {
		t.Errorf("signupStore has %d entries, want 1", len(signupStore))
	}

	// Should only have one entry in namespace index
	if len(namespaceIndex) != 1 {
		t.Errorf("namespaceIndex has %d entries, want 1", len(namespaceIndex))
	}
}

func TestGetSignupStatus(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	// Create a test signup
	namespace := "test-ns"
	id := RecordSignup(namespace)

	tests := []struct {
		name       string
		id         string
		wantExists bool
	}{
		{
			name:       "get existing signup",
			id:         id,
			wantExists: true,
		},
		{
			name:       "get non-existent signup",
			id:         "non-existent-uuid",
			wantExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signup, exists := GetSignupStatus(tt.id)
			if exists != tt.wantExists {
				t.Errorf("GetSignupStatus() exists = %v, want %v", exists, tt.wantExists)
			}
			if tt.wantExists && signup == nil {
				t.Error("GetSignupStatus() returned nil for existing signup")
			}
			if !tt.wantExists && signup != nil {
				t.Error("GetSignupStatus() returned non-nil for non-existent signup")
			}
		})
	}
}

func TestGetSignupByNamespace(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	// Create test signups
	ns1 := "test-ns-1"
	ns2 := "test-ns-2"
	id1 := RecordSignup(ns1)
	id2 := RecordSignup(ns2)

	tests := []struct {
		name       string
		namespace  string
		wantID     string
		wantExists bool
	}{
		{
			name:       "get signup by existing namespace 1",
			namespace:  ns1,
			wantID:     id1,
			wantExists: true,
		},
		{
			name:       "get signup by existing namespace 2",
			namespace:  ns2,
			wantID:     id2,
			wantExists: true,
		},
		{
			name:       "get signup by non-existent namespace",
			namespace:  "non-existent-ns",
			wantID:     "",
			wantExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signup, exists := GetSignupByNamespace(tt.namespace)
			if exists != tt.wantExists {
				t.Errorf("GetSignupByNamespace() exists = %v, want %v", exists, tt.wantExists)
			}
			if tt.wantExists {
				if signup == nil {
					t.Error("GetSignupByNamespace() returned nil for existing namespace")
				}
				if signup.ID != tt.wantID {
					t.Errorf("GetSignupByNamespace() ID = %v, want %v", signup.ID, tt.wantID)
				}
				if signup.Namespace != tt.namespace {
					t.Errorf("GetSignupByNamespace() namespace = %v, want %v", signup.Namespace, tt.namespace)
				}
			} else {
				if signup != nil {
					t.Error("GetSignupByNamespace() returned non-nil for non-existent namespace")
				}
			}
		})
	}
}

func TestNamespaceUniqueness(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	namespace := "test-ns"

	// Create multiple signups for same namespace
	ids := make([]string, 5)
	for i := 0; i < 5; i++ {
		ids[i] = RecordSignup(namespace)
	}

	// All IDs should be the same (namespace uniqueness)
	for i := 1; i < len(ids); i++ {
		if ids[i] != ids[0] {
			t.Errorf("RecordSignup(%d) = %v, want %v (same as first)", i, ids[i], ids[0])
		}
	}

	// Should only have one entry in store
	if len(signupStore) != 1 {
		t.Errorf("signupStore has %d entries, want 1", len(signupStore))
	}

	// Should only have one entry in namespace index
	if len(namespaceIndex) != 1 {
		t.Errorf("namespaceIndex has %d entries, want 1", len(namespaceIndex))
	}
}

func TestReconstructSignup(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	namespace := "test-ns"

	// Reconstruct signup from existing resources
	id := ReconstructSignup(namespace)
	if id == "" {
		t.Fatal("ReconstructSignup() returned empty ID")
	}

	// Verify signup is in store
	signup, exists := signupStore[id]
	if !exists {
		t.Error("Reconstructed signup not found in store")
	}
	if signup.Namespace != namespace {
		t.Errorf("Reconstructed signup namespace = %v, want %v", signup.Namespace, namespace)
	}
	if signup.ID != id {
		t.Errorf("Reconstructed signup ID = %v, want %v", signup.ID, id)
	}
	if signup.Timestamp.IsZero() {
		t.Error("Reconstructed signup has zero timestamp")
	}

	// Verify namespace index is updated
	indexedID, exists := namespaceIndex[namespace]
	if !exists {
		t.Error("Namespace not found in index after reconstruction")
	}
	if indexedID != id {
		t.Errorf("Namespace index points to %v, want %v", indexedID, id)
	}
}

func TestReconstructSignup_IdempotentForExistingEntry(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	namespace := "test-ns"

	// Create an existing signup (simulating it was already reconstructed)
	existingID := RecordSignup(namespace)

	// Try to reconstruct again - should return existing ID
	id := ReconstructSignup(namespace)
	if id != existingID {
		t.Errorf("ReconstructSignup() with existing entry = %v, want %v", id, existingID)
	}

	// Should only have one entry in store
	if len(signupStore) != 1 {
		t.Errorf("signupStore has %d entries, want 1", len(signupStore))
	}

	// Should only have one entry in namespace index
	if len(namespaceIndex) != 1 {
		t.Errorf("namespaceIndex has %d entries, want 1", len(namespaceIndex))
	}
}

func TestReconstructSignup_GeneratesNewUUID(t *testing.T) {
	// Reset stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	// Reconstruct multiple times for different namespaces
	id1 := ReconstructSignup("ns-1")
	id2 := ReconstructSignup("ns-2")
	id3 := ReconstructSignup("ns-3")

	// All IDs should be different (each reconstruction generates a new UUID)
	if id1 == id2 || id1 == id3 || id2 == id3 {
		t.Error("ReconstructSignup() generated duplicate UUIDs for different namespaces")
	}

	// Should have three entries in store
	if len(signupStore) != 3 {
		t.Errorf("signupStore has %d entries, want 3", len(signupStore))
	}
}

func TestReconstructSignup_AfterServerRestart(t *testing.T) {
	// Simulate scenario: server had a signup, then restarted and lost tracking data

	// Initial state: create a signup
	originalNamespace := "test-ns"
	originalID := RecordSignup(originalNamespace)

	// Verify original signup exists
	signup, exists := GetSignupByNamespace(originalNamespace)
	if !exists || signup.ID != originalID {
		t.Fatal("Original signup not found")
	}

	// Simulate server restart: clear in-memory stores
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	// After restart: tracking data is lost
	signup, exists = GetSignupByNamespace(originalNamespace)
	if exists {
		t.Error("Signup still exists after simulated restart (stores should be empty)")
	}

	// Reconstruct from existing Kubernetes resources
	newID := ReconstructSignup(originalNamespace)
	if newID == "" {
		t.Fatal("ReconstructSignup() returned empty ID")
	}

	// New ID will be different from original (UUID is regenerated)
	// This is expected behavior - original UUID is lost after restart
	if newID == originalID {
		t.Log("Note: New UUID happens to match original (very unlikely but possible)")
	}

	// Verify reconstructed signup is queryable
	signup, exists = GetSignupByNamespace(originalNamespace)
	if !exists {
		t.Error("Reconstructed signup not found by namespace")
	}
	if signup.ID != newID {
		t.Errorf("Reconstructed signup ID = %v, want %v", signup.ID, newID)
	}

	// Verify can also query by new ID
	signup, exists = GetSignupStatus(newID)
	if !exists {
		t.Error("Reconstructed signup not found by ID")
	}
	if signup.Namespace != originalNamespace {
		t.Errorf("Reconstructed signup namespace = %v, want %v", signup.Namespace, originalNamespace)
	}
}
