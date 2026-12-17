//go:build !windows

package util

func enableVT() bool { return true }
