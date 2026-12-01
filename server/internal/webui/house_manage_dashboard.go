package webui

import "strconv"

func houseManageScanPath(houseID string) string {
	return houseManagePath(houseID) + "?tab=scan"
}

func manageDeviceCount(devices []AppDeviceData, filter string) int {
	count := 0
	for _, device := range devices {
		if (filter == "on" && device.State == "on" && device.Availability == "online") ||
			(filter == "offline" && device.Availability == "offline") {
			count++
		}
	}
	return count
}

func manageBrightnessLabel(device AppDeviceData) string {
	if device.LightBrightness == nil {
		return "--"
	}
	return strconv.Itoa(*device.LightBrightness) + "%"
}

func manageAvailabilityLabel(device AppDeviceData) string {
	if device.Availability == "" || device.Availability == "unknown" {
		return "--"
	}
	return device.Availability
}

func manageStateLabel(device AppDeviceData) string {
	if device.State == "" {
		return "--"
	}
	return device.State
}

func manageAddressLabel(device AppDeviceData) string {
	if device.IntegrationIP == "" {
		return "--"
	}
	return device.IntegrationIP
}
