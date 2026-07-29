package tests

import (
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"redis-lite/server"
)

func TestServerStress(t *testing.T) {
	s, err := server.NewServer()
	if err != nil {
		t.Fatalf("failed to create server: %v", err)
	}

	go s.Start()
	defer s.Stop()

	clients := 50
	requestsPerClient := 10000

	start := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < clients; i++ {
		wg.Add(1)

		go func(clientID int) {
			defer wg.Done()

			conn, err := net.Dial("tcp", ":6379")
			if err != nil {
				t.Errorf("client %d failed to connect: %v", clientID, err)
				return
			}

			defer func() {
				_ = conn.Close()
			}()

			buf := make([]byte, 1024)

			for j := 0; j < requestsPerClient; j++ {
				cmd := fmt.Sprintf("SET key_%d_%d val\n", clientID, j)

				_, err = conn.Write([]byte(cmd))
				if err != nil {
					t.Errorf("write failed: %v", err)
					return
				}

				_, err = conn.Read(buf)
				if err != nil {
					t.Logf("read failed: %v", err)
				}
			}
		}(i)
	}

	wg.Wait()

	elapsed := time.Since(start)

	totalOps := clients * requestsPerClient
	opsPerSec := float64(totalOps) / elapsed.Seconds()

	fmt.Printf("%d clients, %d ops total, %.0f ops/sec\n",
		clients, totalOps, opsPerSec)
}
