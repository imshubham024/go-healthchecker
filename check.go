package main

import (
	"fmt"
	"net"
	"time"
)

func CheckHealth(domain string, port string) string {
	address := domain + ":" + port
	timeout := 5 * time.Second
	conn, err := net.DialTimeout("tcp", address, timeout)
	var status string 
	if err != nil {
		status = fmt.Sprintf("[Down] %v  is unreachable ,\n Error: %v", domain, err)
	}else{
		status=fmt.Sprintf("[Up] %v is reachable ,\n From %v \n To %v",domain,conn.LocalAddr(),conn.RemoteAddr())
	}
	defer conn.Close()
	return status
}
