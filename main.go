package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	args := os.Args
	if len(args) != 2 {
		fmt.Println("usage: %s <ADDRESS>", args[0])
		os.Exit(-1)
	}

	conn, err := net.Dial("tcp", args[1])

	if err != nil {
		fmt.Printf("err: %v\n", err)
		os.Exit(-1)
	}
	err := conn.SetReadDeadline(time.Millisecond)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		os.Exit(-1)
	}
	var buf []byte
	var bytes_read int
	var err error
	while{
		bytes_read, err = conn.Read(buf)
		if err != nil{
			err.
		}
	}
}
