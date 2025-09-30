package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func enableAutoStart(appName string) error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}

	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	return key.SetStringValue(appName, exePath)
}

func main() {
	enableAutoStart("AlwaysShowNotifyIcon")
	baseKey := `Control Panel\NotifyIconSettings`
	k, err := registry.OpenKey(registry.CURRENT_USER, baseKey, registry.READ|registry.WRITE)
	if err != nil {
		log.Fatalf("Failed to open registry key: %v", err)
	}
	defer k.Close()
	hKey := windows.Handle(k)

	for {
		// Wait for changes in the key
		err := windows.RegNotifyChangeKeyValue(
			hKey,
			true, // watch subkeys
			windows.REG_NOTIFY_CHANGE_LAST_SET,
			0,
			false,
		)
		if err != nil {
			log.Printf("RegNotifyChangeKeyValue error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		// Check all subkeys
		subKeys, _ := k.ReadSubKeyNames(-1)
		for _, subKey := range subKeys {
			sk, err := registry.OpenKey(k, subKey, registry.READ|registry.WRITE)
			if err != nil {
				continue
			}

			current, _, err := sk.GetIntegerValue("IsPromoted")
			if err == nil && current == 0 {
				_ = sk.SetDWordValue("IsPromoted", 1)
				fmt.Printf("Reset IsPromoted to 1 for %s\n", subKey)
			}
			sk.Close()
		}
	}

}
