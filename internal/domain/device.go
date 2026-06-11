package domain

import (
	"net"
	"time"
)

type Device struct {
	MAC                          string    `json:"MAC"`
	IP                           string    `json:"IP"`
	Vendor                       string    `json:"Vendor"`
	FirstSeen                    time.Time `json:"FirstSeen"`
	LastSeen                     time.Time `json:"LastSeen"`
	IsUniversallyAdministeredMac bool      `json:"IsUniversallyAdministeredMac"`
	Name                         string    `json:"Name"`
	Type                         string    `json:"Type"`
	IsKnown                      bool      `json:"IsKnown"`
}

type DeviceSummary struct {
	Total               int    `json:"Total"`
	Active              int    `json:"Active"`
	Inactive            int    `json:"Inactive"`
	MostCommonType      string `json:"MostCommonType"`
	MostCommonTypeCount int    `json:"MostCommonTypeCount"`
	LocalMACCount       int    `json:"LocalMACCount"`
	UnregisteredCount   int    `json:"UnregisteredCount"`
	TopVendor           string `json:"TopVendor"`
	TopVendorCount      int    `json:"TopVendorCount"`
}

// localnet con formato 192.168.1.0/24
func IsInsideLocalNetwork(ip string, localNet string) bool {
	_, subnet, err := net.ParseCIDR(localNet)
	if err != nil {
		return false
	}
	parsedIP := net.ParseIP(ip)
	return subnet.Contains(parsedIP)
}
