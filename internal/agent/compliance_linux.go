package agent

func checkFirewall() bool {
	return false
}

func checkDiskEncryption() bool {
	return false
}

func checkPendingUpdates() (int, error) {
	return -1, nil
}
