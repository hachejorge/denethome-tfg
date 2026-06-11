package net

import (
	"bufio"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"denethome/internal/domain"
)

func ScanARP() ([]domain.Device, error) {
	file, err := os.Open("/proc/net/arp")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var devices []domain.Device
	scanner := bufio.NewScanner(file)
	scanner.Scan() // skip header

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 4 {
			devices = append(devices, domain.Device{
				IP:  fields[0],
				MAC: fields[3],
			})
		}
	}
	return devices, nil
}

// ArpingResolveMAC devuelve la MAC asociada a una IP usando arping
func ArpingResolveMAC(ip string) (string, error) {
	cmd := exec.Command("arping", "-c", "1", ip)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}

	// Ejemplo línea:
	// Unicast reply from 192.168.1.80 [0E:37:B0:82:40:45]
	re := regexp.MustCompile(`\[(.*?)\]`)
	matches := re.FindStringSubmatch(string(out))

	if len(matches) >= 2 {
		return matches[1], nil
	}

	return "", nil
}
