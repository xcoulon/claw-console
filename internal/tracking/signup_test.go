package tracking

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordSignup(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	tests := []struct {
		name      string
		namespace string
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
			require.NotEmpty(t, id, "RecordSignup() should return non-empty ID")

			signup, exists := signupStore[id]
			require.True(t, exists, "Signup should exist in store")
			assert.Equal(t, tt.namespace, signup.Namespace)

			indexedID, exists := namespaceIndex[tt.namespace]
			require.True(t, exists, "Namespace should exist in index")
			assert.Equal(t, id, indexedID)
		})
	}
}

func TestRecordSignup_IdempotentForSameNamespace(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	namespace := "test-ns"

	id1 := RecordSignup(namespace)
	require.NotEmpty(t, id1, "First RecordSignup() should return non-empty ID")

	id2 := RecordSignup(namespace)
	assert.Equal(t, id1, id2, "Second RecordSignup() should return same ID")

	assert.Len(t, signupStore, 1, "signupStore should have exactly one entry")
	assert.Len(t, namespaceIndex, 1, "namespaceIndex should have exactly one entry")
}

func TestGetSignupStatus(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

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
			assert.Equal(t, tt.wantExists, exists)

			if tt.wantExists {
				require.NotNil(t, signup, "GetSignupStatus() should return non-nil for existing signup")
			} else {
				assert.Nil(t, signup, "GetSignupStatus() should return nil for non-existent signup")
			}
		})
	}
}

func TestGetSignupByNamespace(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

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
			assert.Equal(t, tt.wantExists, exists)

			if tt.wantExists {
				require.NotNil(t, signup, "GetSignupByNamespace() should return non-nil for existing namespace")
				assert.Equal(t, tt.wantID, signup.ID)
				assert.Equal(t, tt.namespace, signup.Namespace)
			} else {
				assert.Nil(t, signup, "GetSignupByNamespace() should return nil for non-existent namespace")
			}
		})
	}
}

func TestNamespaceUniqueness(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	namespace := "test-ns"

	ids := make([]string, 5)
	for i := range 5 {
		ids[i] = RecordSignup(namespace)
	}

	for i := 1; i < len(ids); i++ {
		assert.Equal(t, ids[0], ids[i], "All RecordSignup calls for same namespace should return same ID")
	}

	assert.Len(t, signupStore, 1, "signupStore should have exactly one entry")
	assert.Len(t, namespaceIndex, 1, "namespaceIndex should have exactly one entry")
}

func TestReconstructSignup(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	namespace := "test-ns"

	id := ReconstructSignup(namespace)
	require.NotEmpty(t, id, "ReconstructSignup() should return non-empty ID")

	signup, exists := signupStore[id]
	require.True(t, exists, "Reconstructed signup should exist in store")
	assert.Equal(t, namespace, signup.Namespace)
	assert.Equal(t, id, signup.ID)
	assert.False(t, signup.Timestamp.IsZero(), "Reconstructed signup should have non-zero timestamp")

	indexedID, exists := namespaceIndex[namespace]
	require.True(t, exists, "Namespace should exist in index after reconstruction")
	assert.Equal(t, id, indexedID)
}

func TestReconstructSignup_IdempotentForExistingEntry(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	namespace := "test-ns"

	existingID := RecordSignup(namespace)

	id := ReconstructSignup(namespace)
	assert.Equal(t, existingID, id, "ReconstructSignup() with existing entry should return existing ID")

	assert.Len(t, signupStore, 1, "signupStore should have exactly one entry")
	assert.Len(t, namespaceIndex, 1, "namespaceIndex should have exactly one entry")
}

func TestReconstructSignup_GeneratesNewUUID(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	id1 := ReconstructSignup("ns-1")
	id2 := ReconstructSignup("ns-2")
	id3 := ReconstructSignup("ns-3")

	assert.NotEqual(t, id1, id2, "ReconstructSignup() should generate different UUIDs for different namespaces")
	assert.NotEqual(t, id1, id3, "ReconstructSignup() should generate different UUIDs for different namespaces")
	assert.NotEqual(t, id2, id3, "ReconstructSignup() should generate different UUIDs for different namespaces")

	assert.Len(t, signupStore, 3, "signupStore should have exactly three entries")
}

func TestReconstructSignup_AfterServerRestart(t *testing.T) {
	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)
	t.Cleanup(func() {
		signupStore = make(map[string]*SignupRequest)
		namespaceIndex = make(map[string]string)
	})

	originalNamespace := "test-ns"
	originalID := RecordSignup(originalNamespace)

	signup, exists := GetSignupByNamespace(originalNamespace)
	require.True(t, exists, "Original signup should exist")
	require.Equal(t, originalID, signup.ID)

	signupStore = make(map[string]*SignupRequest)
	namespaceIndex = make(map[string]string)

	_, exists = GetSignupByNamespace(originalNamespace)
	assert.False(t, exists, "Signup should not exist after simulated restart")

	newID := ReconstructSignup(originalNamespace)
	require.NotEmpty(t, newID, "ReconstructSignup() should return non-empty ID")

	if newID == originalID {
		t.Log("Note: New UUID happens to match original (very unlikely but possible)")
	}

	signup, exists = GetSignupByNamespace(originalNamespace)
	require.True(t, exists, "Reconstructed signup should be queryable by namespace")
	assert.Equal(t, newID, signup.ID)

	signup, exists = GetSignupStatus(newID)
	require.True(t, exists, "Reconstructed signup should be queryable by ID")
	assert.Equal(t, originalNamespace, signup.Namespace)
}
