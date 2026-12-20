package ui

func categoryName(c int) string {
	names := map[int]string{
		0:  "No information",
		1:  "No ADS-B category",
		2:  "Light",
		3:  "Small",
		4:  "Large",
		5:  "High vortex large",
		6:  "Heavy",
		7:  "High performance",
		8:  "Rotorcraft",
		9:  "Glider",
		10: "Lighter-than-air",
		11: "Parachutist",
		12: "Ultralight",
		14: "UAV",
		15: "Space",
		16: "Surface vehicle (emergency)",
		17: "Surface vehicle (service)",
		18: "Point obstacle",
		19: "Cluster obstacle",
		20: "Line obstacle",
	}
	if n, ok := names[c]; ok {
		return n
	}
	return "Unknown"
}