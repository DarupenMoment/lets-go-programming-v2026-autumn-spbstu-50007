package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "ilia.korolev/task-6/internal/wifi"
)

//go:generate mockery --name=WiFiHandle --testonly --quiet --outpkg wifi_test --output .

var errIface = errors.New("interfaces error")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		rawAddrs []string
		mockErr  error
		wantErr  error
	}{
		{
			name:     "success",
			rawAddrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			name:     "empty",
			rawAddrs: []string{},
		},
		{
			name:    "interfaces error",
			mockErr: errIface,
			wantErr: errIface,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			service := myWifi.New(mockWiFi)

			mockedIfaces := buildInterfaces(t, tc.rawAddrs)
			mockWiFi.On("Interfaces").Return(mockedIfaces, tc.mockErr).Once()

			got, err := service.GetAddresses()
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseAddrs(t, tc.rawAddrs), got)
		})
	}
}

func buildInterfaces(t *testing.T, addrs []string) []*wifi.Interface {
	t.Helper()

	ifaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr, err := net.ParseMAC(addrStr)
		require.NoError(t, err)

		ifaces = append(ifaces, &wifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
		})
	}

	return ifaces
}

func parseAddrs(t *testing.T, addrs []string) []net.HardwareAddr {
	t.Helper()

	res := make([]net.HardwareAddr, 0, len(addrs))

	for _, addrStr := range addrs {
		hwAddr, err := net.ParseMAC(addrStr)
		require.NoError(t, err)

		res = append(res, hwAddr)
	}

	return res
}
