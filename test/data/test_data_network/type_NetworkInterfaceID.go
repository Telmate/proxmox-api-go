package test_data_network

import "strings"

func NetworkInterfaceID_Error_Characters() []string {
	return strings.Split("`~!@#$%^&*()=+{}[]|\\;:'\"<,>?/", "")
}

func NetworkInterfaceID_Illegals() []string {
	return []string{".", ".."}
}

func NetworkInterfaceID_Max_Legal() string {
	return "vmbr01234567890"
}

func NetworkInterfaceID_Max_Illegal() string {
	return NetworkInterfaceID_Max_Legal() + "0"
}

func NetworkInterfaceID_Legal() string {
	return "vmbr0"
}

func NetworkInterfaceID_Legals() []string {
	legalRunes := strings.Split("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890_-", "")
	legalStrings := []string{
		"eth0",
		"vmbr0",
		"eth0.100",
		"bond0",
		NetworkInterfaceID_Legal(),
		NetworkInterfaceID_Max_Legal(),
	}
	return append(legalRunes, legalStrings[:]...)
}

func NetworkInterfaceID_Bond_Legal() string {
	return "bond0"
}

func NetworkInterfaceID_Bond_Illegal() string {
	return "testbond0"
}
