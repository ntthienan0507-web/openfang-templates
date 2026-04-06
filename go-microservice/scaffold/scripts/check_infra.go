package main

import (
	"context"
	"fmt"
	"net"
	"time"
)

func check(name, addr string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		fmt.Printf("  %s (%s): FAIL — %v\n", name, addr, err)
		return
	}
	conn.Close()
	fmt.Printf("  %s (%s): OK\n", name, addr)
}

func main() {
	fmt.Println("Checking infra connections:")
	check("MongoDB", "localhost:27017")
	check("Redis", "localhost:6379")
	check("Kafka", "localhost:9092")
}
