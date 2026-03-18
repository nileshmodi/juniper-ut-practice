package mock

import (
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewSuccessfulInterfaceAddrs_InvokedOnce_ReturnsPrivateIPWithNoError verifies
// that the function returned by NewSuccessfulInterfaceAddrs yields exactly one
// *net.IPNet entry with IP 192.168.0.1 and no error.
func TestNewSuccessfulInterfaceAddrs_InvokedOnce_ReturnsPrivateIPWithNoError(t *testing.T) {
	t.Parallel()

	actualAddrs, actualErr := NewSuccessfulInterfaceAddrs()()

	require.NoError(t, actualErr)
	require.Len(t, actualAddrs, 1)

	actualIPNet, ok := actualAddrs[0].(*net.IPNet)
	require.True(t, ok, "expected address to be *net.IPNet")
	assert.Equal(t, net.IP{192, 168, 0, 1}, actualIPNet.IP)
}

// TestNewFailingInterfaceAddrs_InvokedOnce_ReturnsNilAddrsWithSentinelError verifies
// that the function returned by NewFailingInterfaceAddrs yields nil addresses and
// exactly the ErrFailedToGetAddresses sentinel, enabling errors.Is matching.
func TestNewFailingInterfaceAddrs_InvokedOnce_ReturnsNilAddrsWithSentinelError(t *testing.T) {
	t.Parallel()

	actualAddrs, actualErr := NewFailingInterfaceAddrs()()

	require.ErrorIs(t, actualErr, ErrFailedToGetAddresses)
	assert.Nil(t, actualAddrs)
}

// TestNewNilInterfaceAddrs_InvokedOnce_ReturnsEmptySliceWithNoError verifies that
// the function returned by NewNilInterfaceAddrs yields an empty (non-nil) address
// slice and no error.
func TestNewNilInterfaceAddrs_InvokedOnce_ReturnsEmptySliceWithNoError(t *testing.T) {
	t.Parallel()

	actualAddrs, actualErr := NewNilInterfaceAddrs()()

	require.NoError(t, actualErr)
	assert.Empty(t, actualAddrs)
	assert.NotNil(t, actualAddrs)
}
