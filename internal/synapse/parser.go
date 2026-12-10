package synapse

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const devicesMarker = "devices:"
const reverseReadBlockSize = 64 * 1024

type localizedName map[string]string

type rawDevice struct {
	SerialNumber  string        `json:"serialNumber"`
	Name          localizedName `json:"name"`
	ProductName   localizedName `json:"productName"`
	Category      string        `json:"category"`
	ActiveProfile string        `json:"activeProfile"`
	Profiles      []struct {
		GUID string `json:"guid"`
		Name string `json:"name"`
	} `json:"profiles"`
	PowerStatus *struct {
		ChargingStatus string `json:"chargingStatus"`
		Level          int    `json:"level"`
	} `json:"powerStatus"`
}

func ParseDevicesFromLog(r io.Reader) ([]Device, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 64*1024*1024)

	var latest []Device
	for scanner.Scan() {
		line := scanner.Text()
		devices, ok, err := ParseDevicesLine(line)
		if err != nil {
			return nil, err
		}
		if ok {
			latest = devices
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return latest, nil
}

func ParseLatestDevicesFromLog(r io.ReaderAt, size int64) ([]Device, error) {
	snapshot, _, err := ParseLatestDeviceSnapshot(r, size)
	return snapshot.BatteryDevices, err
}

func ParseLatestDeviceSnapshot(r io.ReaderAt, size int64) (DeviceSnapshot, bool, error) {
	var snapshot DeviceSnapshot
	var found bool
	var latestParseErr error
	err := scanLogBackward(r, size, func(line string) bool {
		parsed, ok, err := parseDeviceSnapshot(line)
		if err != nil && latestParseErr == nil {
			latestParseErr = err
		}
		if ok {
			snapshot, found = parsed, true
		}
		return ok
	})
	if err == nil && !found {
		err = latestParseErr
	}
	return snapshot, found, err
}

func scanLogBackward(r io.ReaderAt, size int64, visit func(string) bool) error {
	var pending []byte
	for offset := size; offset > 0; {
		readSize := int64(reverseReadBlockSize)
		if offset < readSize {
			readSize = offset
		}
		offset -= readSize

		chunk := make([]byte, readSize)
		n, err := r.ReadAt(chunk, offset)
		if err != nil && err != io.EOF {
			return err
		}

		combined := append(chunk[:n], pending...)
		lines := bytes.Split(combined, []byte{'\n'})

		start := 0
		if offset > 0 {
			pending = append([]byte(nil), lines[0]...)
			start = 1
		}

		for i := len(lines) - 1; i >= start; i-- {
			line := strings.TrimRight(string(lines[i]), "\r")
			if visit(line) {
				return nil
			}
		}
	}

	return nil
}

func ParseDevicesLine(line string) ([]Device, bool, error) {
	snapshot, ok, err := parseDeviceSnapshot(line)
	return snapshot.BatteryDevices, ok, err
}

func parseDeviceSnapshot(line string) (DeviceSnapshot, bool, error) {
	idx := strings.Index(line, devicesMarker)
	if idx == -1 {
		return DeviceSnapshot{}, false, nil
	}

	payload := strings.TrimSpace(line[idx+len(devicesMarker):])
	start := strings.IndexByte(payload, '[')
	if start == -1 {
		return DeviceSnapshot{}, false, nil
	}

	var raw []rawDevice
	decoder := json.NewDecoder(bytes.NewBufferString(payload[start:]))
	if err := decoder.Decode(&raw); err != nil {
		return DeviceSnapshot{}, false, fmt.Errorf("parse devices json: %w", err)
	}

	snapshot := DeviceSnapshot{BatteryDevices: make([]Device, 0, len(raw))}
	for _, item := range raw {
		name := bestName(item.Name, item.ProductName)
		if item.ActiveProfile != "" {
			for _, profile := range item.Profiles {
				if strings.EqualFold(profile.GUID, item.ActiveProfile) && strings.TrimSpace(profile.Name) != "" {
					snapshot.Profiles = append(snapshot.Profiles, DeviceProfile{
						SerialNumber: item.SerialNumber,
						Name:         name,
						Category:     item.Category,
						Profile:      profile.Name,
					})
					break
				}
			}
		}
		if item.PowerStatus == nil {
			continue
		}
		snapshot.BatteryDevices = append(snapshot.BatteryDevices, Device{
			SerialNumber:   item.SerialNumber,
			Name:           name,
			Category:       item.Category,
			BatteryLevel:   item.PowerStatus.Level,
			ChargingStatus: item.PowerStatus.ChargingStatus,
		})
	}

	return snapshot, true, nil
}

func bestName(names ...localizedName) string {
	for _, name := range names {
		if value := strings.TrimSpace(name["en"]); value != "" {
			return value
		}
		for _, value := range name {
			if value = strings.TrimSpace(value); value != "" {
				return value
			}
		}
	}
	return "Unknown Razer device"
}
