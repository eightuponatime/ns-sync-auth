package main

import (
	"log"

	"github.com/eightuponatime/nsp/internal/server"
	"github.com/eightuponatime/nsp/internal/storage"
	"github.com/eightuponatime/nsp/pkg/logger"
)

func main() {
	logger.Info("Starting SIAO Simulation Server...")

	keyStore, err := storage.NewSQLiteKeyStore("keys.db")
	if err != nil {
		log.Fatalf("Failed to initialize key store: %v", err)
	}
	defer keyStore.Close()

	initTestData(keyStore)

	mu1 := 5.0
	mu2 := 5.0
	mu3 := 5.0
	// capacity of the order between 2 and 3 phase
	// how many requests can stand in the order
	bufferSize := 5

	srv := server.New(8080, keyStore, bufferSize, mu1, mu2, mu3)

	logger.Info("Starting HTTP server on :8080...")
	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func initTestData(ks *storage.SQLiteKeyStore) {
	logger.Info("Initializing test data...")

	clients := []string{"client_A", "client_B", "client_C"}

	for _, clientID := range clients {
		if ks.ClientExists(clientID) {
			continue
		}

		key := generateTestKey(clientID)
		if err := ks.AddClient(clientID, key); err != nil {
			logger.Errorf("Failed to add client %s: %v", clientID, err)
		} else {
			logger.Infof("Added client: %s", clientID)
		}
	}
}

func generateTestKey(seed string) []byte {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte((int(seed[i%len(seed)]) + i) % 256)
	}
	return key
}
