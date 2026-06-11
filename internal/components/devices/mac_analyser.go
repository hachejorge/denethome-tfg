package devices

import (
	"encoding/csv"
	"net"
	gnet "net"
	"os"
	"strings"
	"sync"
)

var (
	ouiOnce sync.Once
	ouiMap  map[uint32]string
)

// isGlobalAndVendor checks if a MAC address is globally administered.
// If so, it returns true and the vendor name (if known).
// Otherwise, it returns false and an empty string.
func isGlobalAndVendor(mac net.HardwareAddr, ouiPath string) (bool, string) {
	if len(mac) != 6 {
		return false, ""
	}

	// U/L bit check: 0 = global, 1 = local
	if mac[0]&0x02 != 0 {
		return false, ""
	}

	loadOUIOnce(ouiPath)

	// Extract OUI (first 24 bits)
	oui := uint32(mac[0])<<16 |
		uint32(mac[1])<<8 |
		uint32(mac[2])

	if vendor, ok := ouiMap[oui]; ok {
		return true, vendor
	}

	return true, "Unknown vendor"
}

func loadOUIOnce(ouiPath string) {
	ouiOnce.Do(func() {
		ouiMap = make(map[uint32]string)

		f, err := os.Open(ouiPath)
		if err != nil {
			panic(err)
		}
		defer f.Close()

		reader := csv.NewReader(f)
		reader.FieldsPerRecord = -1 // Permite filas con distinto número de columnas en el csv

		records, err := reader.ReadAll()
		if err != nil {
			return
		}

		for i, r := range records {
			if i == 0 || len(r) < 3 {
				continue // header o línea inválida
			}

			registry := strings.TrimSpace(r[0])
			if registry != "MA-L" {
				continue // por ahora solo MA-L (/24)
			}

			assignment := strings.TrimSpace(r[1])
			if len(assignment) != 6 {
				continue
			}

			oui, ok := parseHex24(assignment)
			if !ok {
				continue
			}

			vendor := strings.TrimSpace(r[2])
			ouiMap[oui] = vendor
		}
	})
}

func parseHex24(s string) (uint32, bool) {
	var v uint32
	for _, c := range s {
		v <<= 4
		switch {
		case c >= '0' && c <= '9':
			v |= uint32(c - '0')
		case c >= 'A' && c <= 'F':
			v |= uint32(c - 'A' + 10)
		case c >= 'a' && c <= 'f':
			v |= uint32(c - 'a' + 10)
		default:
			return 0, false
		}
	}
	return v, true
}

func NormalizeMAC(mac string) string {
	parsed, err := gnet.ParseMAC(mac)
	if err != nil {
		return ""
	}
	// Formato estándar: 0e:37:b0:82:40:45 → lo pasamos a MAYÚSCULAS
	return strings.ToUpper(parsed.String())
}
