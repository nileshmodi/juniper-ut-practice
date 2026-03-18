package sonyflake

import (
	"errors"
	"net"
	"runtime"
	"testing"
	"time"

	"github.com/sony/sonyflake/v2/mock"
	"github.com/sony/sonyflake/v2/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	errGetMachineID := errors.New("failed to get machine id")

	testCases := []struct {
		name     string
		settings Settings
		err      error
	}{
		{
			name: "invalid bit length for time",
			settings: Settings{
				BitsSequence:  16,
				BitsMachineID: 16,
			},
			err: ErrInvalidBitsTime,
		},
		{
			name: "invalid bit length for sequence number",
			settings: Settings{
				BitsSequence: -1,
			},
			err: ErrInvalidBitsSequence,
		},
		{
			name: "invalid bit length for machine id",
			settings: Settings{
				BitsMachineID: 31,
			},
			err: ErrInvalidBitsMachineID,
		},
		{
			name: "invalid time unit",
			settings: Settings{
				TimeUnit: time.Microsecond,
			},
			err: ErrInvalidTimeUnit,
		},
		{
			name: "start time ahead",
			settings: Settings{
				StartTime: time.Now().Add(time.Minute),
			},
			err: ErrStartTimeAhead,
		},
		{
			name: "cannot get machine id",
			settings: Settings{
				MachineID: func() (int, error) {
					return 0, errGetMachineID
				},
			},
			err: errGetMachineID,
		},
		{
			name: "too large machine id",
			settings: Settings{
				MachineID: func() (int, error) {
					return 1 << defaultBitsMachine, nil
				},
			},
			err: ErrInvalidMachineID,
		},
		{
			name: "negative machine id",
			settings: Settings{
				MachineID: func() (int, error) {
					return -1, nil
				},
			},
			err: ErrInvalidMachineID,
		},
		{
			name: "invalid machine id",
			settings: Settings{
				CheckMachineID: func(int) bool {
					return false
				},
			},
			err: ErrInvalidMachineID,
		},
		{
			name:     "success",
			settings: Settings{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			sf, err := New(tc.settings)

			if !errors.Is(err, tc.err) {
				t.Fatalf("unexpected error: %v", err)
			}

			if err == nil && sf == nil {
				t.Fatal("sonyflake instance must be created")
			}
		})
	}
}

func newSonyflake(t *testing.T, st Settings) *Sonyflake {
	sf, err := New(st)
	if err != nil {
		t.Fatalf("failed to create sonyflake: %v", err)
	}
	return sf
}

func nextID(t *testing.T, sf *Sonyflake) int64 {
	id, err := sf.NextID()
	if err != nil {
		t.Fatalf("failed to generate id: %v", err)
	}
	return id
}

func defaultMachineID(t *testing.T) int {
	ip, err := lower16BitPrivateIP(defaultInterfaceAddrs)
	if err != nil {
		t.Fatalf("failed to get private ip address: %v", err)
	}
	return ip
}

func TestNextID(t *testing.T) {
	start := time.Now()
	sf := newSonyflake(t, Settings{StartTime: start})

	sleepTime := int64(50)
	sf.now = func() time.Time { return start.Add(time.Duration(sleepTime * sf.timeUnit)) }

	id := nextID(t, sf)

	actualTime := sf.timePart(id)
	if actualTime != sleepTime {
		t.Errorf("unexpected time: %d", actualTime)
	}

	actualSequence := sf.sequencePart(id)
	if actualSequence != 0 {
		t.Errorf("unexpected sequence: %d", actualSequence)
	}

	actualMachine := sf.machinePart(id)
	if actualMachine != int64(defaultMachineID(t)) {
		t.Errorf("unexpected machine: %d", actualMachine)
	}

	t.Log("sonyflake id:", id)
	t.Log("decompose:", sf.Decompose(id))
}

func TestNextID_InSequence(t *testing.T) {
	start := time.Now()
	sf := newSonyflake(t, Settings{
		TimeUnit:  time.Millisecond,
		StartTime: start,
	})
	startTime := sf.toInternalTime(start)
	machineID := int64(defaultMachineID(t))

	var numID int
	var lastID int64
	var maxSeq int64

	currentTime := startTime
	for currentTime-startTime < 100 {
		id := nextID(t, sf)
		currentTime = sf.toInternalTime(time.Now())
		numID++

		if id == lastID {
			t.Fatal("duplicated id")
		}
		if id < lastID {
			t.Fatal("must increase with time")
		}
		lastID = id

		parts := sf.Decompose(id)

		actualTime := parts["time"]
		overtime := startTime + actualTime - currentTime
		if overtime > 0 {
			t.Errorf("unexpected overtime: %d", overtime)
		}

		actualSequence := parts["sequence"]
		if actualSequence > maxSeq {
			maxSeq = actualSequence
		}

		actualMachine := parts["machine"]
		if actualMachine != machineID {
			t.Errorf("unexpected machine: %d", actualMachine)
		}
	}

	if maxSeq > 1<<sf.bitsSequence-1 {
		t.Errorf("unexpected max sequence: %d", maxSeq)
	}
	t.Log("max sequence:", maxSeq)
	t.Log("number of id:", numID)
}

func TestNextID_InParallel(t *testing.T) {
	sf1 := newSonyflake(t, Settings{MachineID: func() (int, error) { return 1, nil }})
	sf2 := newSonyflake(t, Settings{MachineID: func() (int, error) { return 2, nil }})

	numCPU := runtime.NumCPU()
	runtime.GOMAXPROCS(numCPU)
	t.Log("number of cpu:", numCPU)

	consumer := make(chan int64)

	const numID = 1000
	generate := func(sf *Sonyflake) {
		for i := 0; i < numID; i++ {
			id := nextID(t, sf)
			consumer <- id
		}
	}

	var numGenerator int
	for i := 0; i < numCPU/2; i++ {
		go generate(sf1)
		go generate(sf2)
		numGenerator += 2
	}

	set := make(map[int64]struct{})
	for i := 0; i < numID*numGenerator; i++ {
		id := <-consumer
		if _, ok := set[id]; ok {
			t.Fatal("duplicated id")
		}
		set[id] = struct{}{}
	}
	t.Log("number of id:", len(set))
}

func pseudoSleep(sf *Sonyflake, period time.Duration) {
	sf.startTime -= int64(period) / sf.timeUnit
}

const year = time.Duration(365*24) * time.Hour

func TestNextID_ReturnsError(t *testing.T) {
	sf := newSonyflake(t, Settings{StartTime: time.Now()})

	pseudoSleep(sf, time.Duration(174)*year)
	nextID(t, sf)

	pseudoSleep(sf, time.Duration(1)*year)
	_, err := sf.NextID()
	if err == nil {
		t.Errorf("time is not over")
	}
}

func TestPrivateIPv4(t *testing.T) {
	testCases := []struct {
		description    string
		expected       net.IP
		interfaceAddrs types.InterfaceAddrs
		error          error
	}{
		{
			description:    "returns an error",
			expected:       nil,
			interfaceAddrs: mock.NewFailingInterfaceAddrs(),
			error:          mock.ErrFailedToGetAddresses,
		},
		{
			description:    "empty address list",
			expected:       nil,
			interfaceAddrs: mock.NewNilInterfaceAddrs(),
			error:          ErrNoPrivateAddress,
		},
		{
			description:    "success",
			expected:       net.IP{192, 168, 0, 1},
			interfaceAddrs: mock.NewSuccessfulInterfaceAddrs(),
			error:          nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			actual, err := privateIPv4(tc.interfaceAddrs)

			if !errors.Is(err, tc.error) {
				t.Fatalf("unexpected error: %v", err)
			}

			if !net.IP.Equal(actual, tc.expected) {
				t.Errorf("unexpected ip: %s", actual)
			}
		})
	}
}

func TestLower16BitPrivateIP(t *testing.T) {
	testCases := []struct {
		description    string
		expected       int
		interfaceAddrs types.InterfaceAddrs
		error          error
	}{
		{
			description:    "returns an error",
			expected:       0,
			interfaceAddrs: mock.NewFailingInterfaceAddrs(),
			error:          mock.ErrFailedToGetAddresses,
		},
		{
			description:    "empty address list",
			expected:       0,
			interfaceAddrs: mock.NewNilInterfaceAddrs(),
			error:          ErrNoPrivateAddress,
		},
		{
			description:    "success",
			expected:       1,
			interfaceAddrs: mock.NewSuccessfulInterfaceAddrs(),
			error:          nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			actual, err := lower16BitPrivateIP(tc.interfaceAddrs)

			if !errors.Is(err, tc.error) {
				t.Fatalf("unexpected error: %v", err)
			}

			if actual != tc.expected {
				t.Errorf("unexpected ip: %d", actual)
			}
		})
	}
}

func TestToTime(t *testing.T) {
	start := time.Now()
	sf := newSonyflake(t, Settings{
		TimeUnit:  time.Millisecond,
		StartTime: start,
	})

	sf.now = func() time.Time { return start }
	id := nextID(t, sf)

	tm := sf.ToTime(id)
	diff := tm.Sub(start)
	if diff < 0 || diff >= time.Duration(sf.timeUnit) {
		t.Errorf("unexpected time: %v", diff)
	}
}

func TestComposeAndDecompose(t *testing.T) {
	now := time.Now()
	sf := newSonyflake(t, Settings{
		TimeUnit:  time.Millisecond,
		StartTime: now,
	})

	testCases := []struct {
		name      string
		time      time.Time
		sequence  int
		machineID int
	}{
		{
			name:      "zero values",
			time:      now,
			sequence:  0,
			machineID: 0,
		},
		{
			name:      "max sequence",
			time:      now,
			sequence:  1<<sf.bitsSequence - 1,
			machineID: 0,
		},
		{
			name:      "max machine id",
			time:      now,
			sequence:  0,
			machineID: 1<<sf.bitsMachine - 1,
		},
		{
			name:      "future time",
			time:      now.Add(time.Hour),
			sequence:  0,
			machineID: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			id, err := sf.Compose(tc.time, tc.sequence, tc.machineID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			parts := sf.Decompose(id)

			// Verify time part
			expectedTime := sf.toInternalTime(tc.time.UTC()) - sf.startTime
			if parts["time"] != expectedTime {
				t.Errorf("time mismatch: got %d, want %d", parts["time"], expectedTime)
			}

			// Verify sequence part
			if parts["sequence"] != int64(tc.sequence) {
				t.Errorf("sequence mismatch: got %d, want %d", parts["sequence"], tc.sequence)
			}

			// Verify machine id part
			if parts["machine"] != int64(tc.machineID) {
				t.Errorf("machine id mismatch: got %d, want %d", parts["machine"], tc.machineID)
			}

			// Verify id part
			if parts["id"] != id {
				t.Errorf("id mismatch: got %d, want %d", parts["id"], id)
			}
		})
	}
}

func TestCompose_ReturnsError(t *testing.T) {
	start := time.Now()
	sf := newSonyflake(t, Settings{StartTime: start})

	testCases := []struct {
		name      string
		time      time.Time
		sequence  int
		machineID int
		err       error
	}{
		{
			name:      "start time ahead",
			time:      start.Add(-time.Second),
			sequence:  0,
			machineID: 0,
			err:       ErrStartTimeAhead,
		},
		{
			name:      "over time limit",
			time:      start.Add(time.Duration(175) * year),
			sequence:  0,
			machineID: 0,
			err:       ErrOverTimeLimit,
		},
		{
			name:      "invalid sequence",
			time:      start,
			sequence:  1 << sf.bitsSequence,
			machineID: 0,
			err:       ErrInvalidSequence,
		},
		{
			name:      "invalid machine id",
			time:      start,
			sequence:  0,
			machineID: 1 << sf.bitsMachine,
			err:       ErrInvalidMachineID,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sf.Compose(tc.time, tc.sequence, tc.machineID)
			if !errors.Is(err, tc.err) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestNew_ValidationEdgeCases_ReturnsExpectedErrors covers the remaining untested
// validation branches in New: BitsSequence upper bound (> 30), BitsMachineID lower
// bound (< 0), and a negative TimeUnit value.
func TestNew_ValidationEdgeCases_ReturnsExpectedErrors(t *testing.T) {
	testCases := []struct {
		name        string
		settings    Settings
		expectedErr error
	}{
		{
			name:        "BitsSequence 31 exceeds upper bound of 30 returns ErrInvalidBitsSequence",
			settings:    Settings{BitsSequence: 31},
			expectedErr: ErrInvalidBitsSequence,
		},
		{
			name:        "BitsMachineID negative -1 returns ErrInvalidBitsMachineID",
			settings:    Settings{BitsMachineID: -1},
			expectedErr: ErrInvalidBitsMachineID,
		},
		{
			name:        "negative TimeUnit returns ErrInvalidTimeUnit",
			settings:    Settings{TimeUnit: -time.Millisecond},
			expectedErr: ErrInvalidTimeUnit,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			actualSF, actualErr := New(testCase.settings)

			require.ErrorIs(t, actualErr, testCase.expectedErr)
			assert.Nil(t, actualSF)
		})
	}
}

// TestNew_CustomBitLengths_AppliesProvidedValues verifies that non-zero BitsSequence
// and BitsMachineID settings are stored directly on the Sonyflake instance, exercising
// the else branches that would otherwise default to the built-in constants.
func TestNew_CustomBitLengths_AppliesProvidedValues(t *testing.T) {
	testCases := []struct {
		name                string
		settings            Settings
		expectedBitsSeq     int
		expectedBitsMachine int
	}{
		{
			name: "custom BitsSequence 4 is applied instead of default 8",
			settings: Settings{
				BitsSequence: 4,
				MachineID:    func() (int, error) { return 1, nil },
			},
			expectedBitsSeq:     4,
			expectedBitsMachine: defaultBitsMachine,
		},
		{
			name: "custom BitsMachineID 8 is applied instead of default 16",
			settings: Settings{
				BitsMachineID: 8,
				MachineID:     func() (int, error) { return 1, nil },
			},
			expectedBitsSeq:     defaultBitsSequence,
			expectedBitsMachine: 8,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			actualSF, actualErr := New(testCase.settings)

			require.NoError(t, actualErr)
			require.NotNil(t, actualSF)
			assert.Equal(t, testCase.expectedBitsSeq, actualSF.bitsSequence)
			assert.Equal(t, testCase.expectedBitsMachine, actualSF.bitsMachine)
		})
	}
}

// TestCompose_NegativeInputs_ReturnsInvalidError verifies that passing a negative
// sequence or a negative machineID to Compose returns the appropriate sentinel error,
// exercising the lower-bound branches not covered by the existing tests.
func TestCompose_NegativeInputs_ReturnsInvalidError(t *testing.T) {
	composeStart := time.Now()
	instance, instanceErr := New(Settings{StartTime: composeStart})
	require.NoError(t, instanceErr)
	require.NotNil(t, instance)

	testCases := []struct {
		name        string
		sequence    int
		machineID   int
		expectedErr error
	}{
		{
			name:        "negative sequence -1 returns ErrInvalidSequence",
			sequence:    -1,
			machineID:   0,
			expectedErr: ErrInvalidSequence,
		},
		{
			name:        "negative machineID -1 returns ErrInvalidMachineID",
			sequence:    0,
			machineID:   -1,
			expectedErr: ErrInvalidMachineID,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, actualErr := instance.Compose(composeStart, testCase.sequence, testCase.machineID)

			require.ErrorIs(t, actualErr, testCase.expectedErr)
		})
	}
}

// TestIsPrivateIPv4_AllRanges_ReturnsExpectedResult verifies that isPrivateIPv4 correctly
// classifies nil, all RFC1918 private ranges, RFC3927 link-local, and public addresses,
// including boundary values at the edges of each range.
func TestIsPrivateIPv4_AllRanges_ReturnsExpectedResult(t *testing.T) {
	testCases := []struct {
		name           string
		ip             net.IP
		expectedResult bool
	}{
		{
			name:           "nil ip returns false",
			ip:             nil,
			expectedResult: false,
		},
		{
			name:           "10.0.0.1 class A private range returns true",
			ip:             net.IP{10, 0, 0, 1},
			expectedResult: true,
		},
		{
			name:           "172.15.0.1 just below class B private range lower boundary returns false",
			ip:             net.IP{172, 15, 0, 1},
			expectedResult: false,
		},
		{
			name:           "172.16.0.1 at class B private range lower boundary returns true",
			ip:             net.IP{172, 16, 0, 1},
			expectedResult: true,
		},
		{
			name:           "172.31.0.1 at class B private range upper boundary returns true",
			ip:             net.IP{172, 31, 0, 1},
			expectedResult: true,
		},
		{
			name:           "172.32.0.1 just above class B private range upper boundary returns false",
			ip:             net.IP{172, 32, 0, 1},
			expectedResult: false,
		},
		{
			name:           "192.168.1.1 class C private range returns true",
			ip:             net.IP{192, 168, 1, 1},
			expectedResult: true,
		},
		{
			name:           "192.169.1.1 outside class C private range returns false",
			ip:             net.IP{192, 169, 1, 1},
			expectedResult: false,
		},
		{
			name:           "169.254.1.1 link-local range returns true",
			ip:             net.IP{169, 254, 1, 1},
			expectedResult: true,
		},
		{
			name:           "169.253.1.1 outside link-local range returns false",
			ip:             net.IP{169, 253, 1, 1},
			expectedResult: false,
		},
		{
			name:           "8.8.8.8 public ip returns false",
			ip:             net.IP{8, 8, 8, 8},
			expectedResult: false,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			actualResult := isPrivateIPv4(testCase.ip)

			assert.Equal(t, testCase.expectedResult, actualResult)
		})
	}
}

// TestPrivateIPv4_NonIPNetAddress_ReturnsNoPrivateAddressError verifies that addresses
// which are not *net.IPNet (e.g. *net.IPAddr) are silently skipped, causing
// ErrNoPrivateAddress to be returned when no valid private address exists.
func TestPrivateIPv4_NonIPNetAddress_ReturnsNoPrivateAddressError(t *testing.T) {
	nonIPNetAddrs := func() ([]net.Addr, error) {
		return []net.Addr{&net.IPAddr{IP: net.IP{192, 168, 0, 1}}}, nil
	}

	actualIP, actualErr := privateIPv4(nonIPNetAddrs)

	require.ErrorIs(t, actualErr, ErrNoPrivateAddress)
	assert.Nil(t, actualIP)
}

// TestPrivateIPv4_LoopbackAddress_ReturnsNoPrivateAddressError verifies that loopback
// addresses (127.x.x.x) are silently skipped, causing ErrNoPrivateAddress to be returned.
func TestPrivateIPv4_LoopbackAddress_ReturnsNoPrivateAddressError(t *testing.T) {
	loopbackAddrs := func() ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: net.IP{127, 0, 0, 1}, Mask: net.IPMask{255, 0, 0, 0}}}, nil
	}

	actualIP, actualErr := privateIPv4(loopbackAddrs)

	require.ErrorIs(t, actualErr, ErrNoPrivateAddress)
	assert.Nil(t, actualIP)
}

// TestPrivateIPv4_NonPrivateIPv4Address_ReturnsNoPrivateAddressError verifies that
// a valid non-loopback IPv4 address that does not fall in any private range is skipped,
// causing ErrNoPrivateAddress to be returned.
func TestPrivateIPv4_NonPrivateIPv4Address_ReturnsNoPrivateAddressError(t *testing.T) {
	publicIPAddrs := func() ([]net.Addr, error) {
		return []net.Addr{&net.IPNet{IP: net.IP{8, 8, 8, 8}, Mask: net.IPMask{255, 255, 255, 255}}}, nil
	}

	actualIP, actualErr := privateIPv4(publicIPAddrs)

	require.ErrorIs(t, actualErr, ErrNoPrivateAddress)
	assert.Nil(t, actualIP)
}
