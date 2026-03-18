package awsutil

import (
	"errors"
	"io"
	"io/ioutil"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubRoundTripper is a test double for http.RoundTripper that intercepts every
// outbound HTTP request and returns a preset response without making real network calls.
type stubRoundTripper struct {
	response     *http.Response
	roundTripErr error
}

func (s *stubRoundTripper) RoundTrip(_ *http.Request) (*http.Response, error) {
	if s.roundTripErr != nil {
		return nil, s.roundTripErr
	}
	return s.response, nil
}

// errorReader is a test double io.Reader that immediately returns the configured
// error on every Read call, simulating a broken HTTP response body.
type errorReader struct {
	readErr error
}

func (e *errorReader) Read(_ []byte) (int, error) {
	return 0, e.readErr
}

// overrideDefaultTransport replaces http.DefaultTransport with the given stub for
// the duration of the test, restoring the original via t.Cleanup.
// Tests using this helper must NOT call t.Parallel() because http.DefaultTransport
// is a package-level global and concurrent mutations cause data races.
func overrideDefaultTransport(t *testing.T, stub http.RoundTripper) {
	t.Helper()
	original := http.DefaultTransport
	http.DefaultTransport = stub
	t.Cleanup(func() { http.DefaultTransport = original })
}

// stubResponse is a convenience constructor that builds an *http.Response whose body
// is an io.ReadCloser wrapping the given string content.
func stubResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Body:       ioutil.NopCloser(strings.NewReader(body)),
	}
}

// TestAmazonEC2PrivateIPv4_AllBranches_ReturnsExpectedResults exercises every
// reachable branch in amazonEC2PrivateIPv4 using a stub HTTP transport.
// Sub-tests are intentionally sequential (no t.Parallel) because each one
// mutates the package-level http.DefaultTransport.
func TestAmazonEC2PrivateIPv4_AllBranches_ReturnsExpectedResults(t *testing.T) {
	testCases := []struct {
		name        string
		transport   http.RoundTripper
		expectedIP  string
		expectError bool
	}{
		{
			name: "HTTP request fails returns error and nil IP",
			transport: &stubRoundTripper{
				roundTripErr: errors.New("connection refused"),
			},
			expectError: true,
		},
		{
			name: "response body read error returns error and nil IP",
			transport: &stubRoundTripper{
				response: &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(&errorReader{readErr: errors.New("read error")}),
				},
			},
			expectError: true,
		},
		{
			name: "response body is not a valid IP address returns error and nil IP",
			transport: &stubRoundTripper{
				response: stubResponse(http.StatusOK, "not-an-ip-address"),
			},
			expectError: true,
		},
		{
			name: "response body contains valid IPv4 returns parsed IP",
			transport: &stubRoundTripper{
				response: stubResponse(http.StatusOK, "10.0.1.2"),
			},
			expectedIP:  "10.0.1.2",
			expectError: false,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			overrideDefaultTransport(t, testCase.transport)

			actualIP, actualErr := amazonEC2PrivateIPv4()

			if testCase.expectError {
				require.Error(t, actualErr)
				assert.Nil(t, actualIP)
			} else {
				require.NoError(t, actualErr)
				require.NotNil(t, actualIP)
				assert.Equal(t, testCase.expectedIP, actualIP.String())
			}
		})
	}
}

// TestAmazonEC2MachineID_ValidResponse_ReturnsLower16Bits verifies that the lower
// 16 bits of the EC2 private IPv4 address are returned as the machine ID.
// For IP 10.0.1.2: ip[2]=1, ip[3]=2 → machine ID = 1*256 + 2 = 258.
// Note: t.Parallel() is not called because http.DefaultTransport is a mutable global.
func TestAmazonEC2MachineID_ValidResponse_ReturnsLower16Bits(t *testing.T) {
	overrideDefaultTransport(t, &stubRoundTripper{
		response: stubResponse(http.StatusOK, "10.0.1.2"),
	})

	actualMachineID, actualErr := AmazonEC2MachineID()

	require.NoError(t, actualErr)
	assert.Equal(t, uint16(258), actualMachineID) // ip[2]<<8 + ip[3] = 1*256 + 2 = 258
}

// TestAmazonEC2MachineID_HTTPRequestFails_ReturnsError verifies that when the HTTP
// request to the metadata endpoint fails, AmazonEC2MachineID returns 0 and propagates
// the error from amazonEC2PrivateIPv4.
// Note: t.Parallel() is not called because http.DefaultTransport is a mutable global.
func TestAmazonEC2MachineID_HTTPRequestFails_ReturnsError(t *testing.T) {
	overrideDefaultTransport(t, &stubRoundTripper{
		roundTripErr: errors.New("network unreachable"),
	})

	actualMachineID, actualErr := AmazonEC2MachineID()

	require.Error(t, actualErr)
	assert.Equal(t, uint16(0), actualMachineID)
}

// TestTimeDifference_CommandNotFound_ReturnsError is an integration test that verifies
// TimeDifference returns an error when the ntpdate binary cannot be executed.
// On Windows the binary does not exist; on Linux it must be installed separately.
func TestTimeDifference_CommandNotFound_ReturnsError(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	_, actualErr := TimeDifference("192.0.2.1") // TEST-NET-1, non-routable per RFC 5737

	require.Error(t, actualErr)
}

// TODO(testability): The following branches inside TimeDifference cannot be unit-tested
// without modifying production code to support exec.Command injection:
//
//   - Happy path: ntpdate executes successfully, regex matches "offset X sec", and
//     strconv.ParseFloat converts X to a float64 → covered only by a real ntpdate call.
//   - Regex mismatch path: CombinedOutput succeeds but the output does not contain
//     "offset X sec" → requires controlling exec output.
//   - ParseFloat failure path: regex matches but the captured group is not a valid
//     float64 string → requires controlling exec output.
//
// To make these branches testable without production changes, the exec.Command call
// would need to be wrapped behind an injectable function variable or interface.
