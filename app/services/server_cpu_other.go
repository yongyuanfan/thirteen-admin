//go:build !linux

package services

import "errors"

func readHostCPUTimes() (idle, total uint64, err error) {
	return 0, 0, errors.New("host cpu sampling is only supported on linux")
}
