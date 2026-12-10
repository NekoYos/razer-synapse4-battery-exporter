package synapse

type Device struct {
	SerialNumber   string
	Name           string
	Category       string
	BatteryLevel   int
	ChargingStatus string
}

type DeviceProfile struct {
	SerialNumber string
	Name         string
	Category     string
	Profile      string
}

type DeviceSnapshot struct {
	BatteryDevices []Device
	Profiles       []DeviceProfile
}
