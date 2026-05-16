package config

import "fmt"

func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port %d out of valid range (1-65535)", port)
	}
	return nil
}

func ValidateMemoryMB(mb int) error {
	if mb < 64 {
		return fmt.Errorf("memory %dMB below minimum 64MB", mb)
	}
	if mb > 65536 {
		return fmt.Errorf("memory %dMB exceeds maximum 64GB", mb)
	}
	return nil
}
