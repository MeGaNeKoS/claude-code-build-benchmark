package app

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const defaultListenAddress = "127.0.0.1:8080"

type settings struct {
	listen       string
	databasePath string
	zone         *time.Location
}

func loadSettings(getenv func(string) string) (settings, error) {
	listen := getenv("ROOM_BOOKING_LISTEN")
	if listen == "" {
		listen = defaultListenAddress
	}
	if !isLoopbackAddress(listen) {
		return settings{}, errors.New("ROOM_BOOKING_LISTEN requires a loopback IP and a port from 1 through 65535")
	}
	databasePath := getenv("ROOM_BOOKING_DB")
	if strings.TrimSpace(databasePath) == "" {
		return settings{}, errors.New("ROOM_BOOKING_DB requires a local database file path")
	}
	zoneName := getenv("ROOM_BOOKING_ZONE")
	if zoneName == "" || zoneName == "Local" {
		return settings{}, errors.New("ROOM_BOOKING_ZONE requires an IANA time zone")
	}
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		return settings{}, errors.New("ROOM_BOOKING_ZONE requires an IANA time zone")
	}
	return settings{listen: listen, databasePath: databasePath, zone: zone}, nil
}

func isLoopbackAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.IsLoopback() || ip.Zone() != "" {
		return false
	}
	number, err := strconv.ParseUint(port, 10, 16)
	return err == nil && number > 0
}
