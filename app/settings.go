package app

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	accountsservice "room-booking/services/accounts"
)

const defaultListenAddress = "127.0.0.1:8080"

type settings struct {
	listen       string
	databasePath string
	zone         *time.Location
	admin        accountsservice.Credentials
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
	admin, err := loadAdmin(getenv)
	if err != nil {
		return settings{}, err
	}
	return settings{listen: listen, databasePath: databasePath, zone: zone, admin: admin}, nil
}

func loadAdmin(getenv func(string) string) (accountsservice.Credentials, error) {
	admin, err := accountsservice.NewCredentials(getenv("ROOM_BOOKING_ADMIN_EMAIL"), getenv("ROOM_BOOKING_ADMIN_PASSWORD"))
	if err == nil {
		return admin, nil
	}
	var invalid *accountsservice.ValidationError
	if errors.As(err, &invalid) && invalid.Fields[0].Field == "email" {
		return accountsservice.Credentials{}, errors.New("ROOM_BOOKING_ADMIN_EMAIL requires a valid email address")
	}
	return accountsservice.Credentials{}, errors.New("ROOM_BOOKING_ADMIN_PASSWORD requires 12 through 128 characters")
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
