package storage

type KeyStore interface {
	ClientExists(clientID string) bool
	AddClient(clientID string, key []byte) error
}
