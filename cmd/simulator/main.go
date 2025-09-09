package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"game-engine/internal/models"
)

func main() {
	// parse CLI args
	n := flag.Int("n", 100, "number of users to simulate")
	url := flag.String("url", "http://localhost:8080/submit", "submit endpoint")
	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	var wg sync.WaitGroup
	wg.Add(*n)

	for i := 1; i <= *n; i++ {
		go func(userID int) {
			defer wg.Done()

			// random delay 10–1000ms
			delay := time.Duration(rand.Intn(991)+10) * time.Millisecond
			time.Sleep(delay)

			// random correctness
			correct := rand.Intn(2) == 1

			sub := models.Submission{
				UserID:  int64(userID),
				Correct: correct,
			}

			// encode JSON
			body, _ := json.Marshal(sub)

			resp, err := http.Post(*url, "application/json", bytes.NewBuffer(body))
			if err != nil {
				fmt.Printf("User %d failed: %v\n", userID, err)
				return
			}
			resp.Body.Close()
		}(i)
	}

	wg.Wait()
	fmt.Printf("Simulation finished: %d users submitted\n", *n)
}
