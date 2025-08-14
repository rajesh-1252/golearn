package tcp

import (
	"fmt"
	"syscall"
)

func TCP() {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_TCP)
	if err != nil {
		fmt.Println("socket connection failed")
	}
	fmt.Println("Raw tcp socket created created")
	defer syscall.Close(fd)
}
