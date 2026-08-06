package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

const autoStartKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const autoStartValueName = "StockBoard"

// isAutoStartEnabled 检查开机自启动是否已注册
func isAutoStartEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, autoStartKeyPath, registry.READ)
	if err != nil {
		return false
	}
	defer key.Close()
	val, _, err := key.GetStringValue(autoStartValueName)
	if err != nil {
		return false
	}
	// 验证注册的路径是否指向当前 exe
	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return false
	}
	return val == exePath
}

// setAutoStart 设置或取消开机自启动
func setAutoStart(enable bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, autoStartKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if enable {
		exePath, err := os.Executable()
		if err != nil {
			return err
		}
		exePath, err = filepath.EvalSymlinks(exePath)
		if err != nil {
			return err
		}
		return key.SetStringValue(autoStartValueName, exePath)
	}
	return key.DeleteValue(autoStartValueName)
}
