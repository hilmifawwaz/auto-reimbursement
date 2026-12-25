package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Only Config crosses the Wails boundary. The ciphertext lives in the same
// settings row so changing the provider and replacing the key is atomic.
type storedConfig struct {
	Config
	EncryptedKey []byte `json:",omitempty"`
}

var errCredential = errors.New("API key tidak tersedia. Masukkan kembali API key di Pengaturan.")

func (s *Service) readConfig() (storedConfig, error) {
	var raw string
	var stored storedConfig
	err := s.db.QueryRow("SELECT body FROM settings WHERE id=1").Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return stored, err
	}
	if err == nil {
		if json.Unmarshal([]byte(raw), &stored) != nil {
			return stored, errors.New("Pengaturan AI tidak dapat dibaca.")
		}
	}
	if stored.Provider == "" {
		stored.Provider = openAICompatible
	}
	if stored.OCRThreshold == 0 {
		stored.OCRThreshold = 40
	}
	// Older versions only stored HasKey and relied on macOS Keychain.
	stored.HasKey = stored.HasKey || len(stored.EncryptedKey) > 0
	return stored, nil
}

// Atomically publish a fully written 0600 file, even if two app instances
// start at the same time. Never overwrite an existing installation key.
func createMaster(path string) error {
	var key [32]byte
	rand.Read(key[:])
	defer clear(key[:])
	f, err := os.CreateTemp(filepath.Dir(path), ".masterkey-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(key[:]); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Link(f.Name(), path); errors.Is(err, os.ErrExist) {
		return nil
	}
	return err
}

func (s *Service) keyCipher(create bool) (cipher.AEAD, error) {
	path := filepath.Join(s.dir, ".masterkey")
	info, err := os.Lstat(path)
	if create && errors.Is(err, os.ErrNotExist) {
		if err = createMaster(path); err != nil {
			return nil, errors.New("Gagal membuat kunci enkripsi lokal.")
		}
		info, err = os.Lstat(path)
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() != 32 {
		return nil, errors.New("Periksa file .masterkey lokal dan izin akses 0600.")
	}
	key, err := os.ReadFile(path)
	defer clear(key)
	if err != nil || len(key) != 32 {
		return nil, errCredential
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errCredential
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// The v1 authentication context must stay byte-identical across app renames.
func (cfg Config) keyContext() []byte {
	return []byte("notadinas:api:v1\x00" + cfg.Provider + "\x00" + cfg.URL)
}

func (s *Service) unlock(stored storedConfig) ([]byte, error) {
	if len(stored.EncryptedKey) == 0 {
		return nil, errCredential
	}
	aead, err := s.keyCipher(false)
	if err != nil {
		return nil, errCredential
	}
	plain, err := aead.Open(nil, nil, stored.EncryptedKey, stored.keyContext())
	if err != nil || len(plain) == 0 {
		return nil, errCredential
	}
	return plain, nil
}

func (s *Service) storeConfig(cfg Config, key string, old storedConfig) error {
	cfg.KeyUnavailable = false
	stored := storedConfig{Config: cfg}
	if key != "" {
		aead, err := s.keyCipher(true)
		if err != nil {
			return err
		}
		stored.EncryptedKey = aead.Seal(nil, nil, []byte(key), cfg.keyContext())
		stored.HasKey = true
	} else if cfg.HasKey {
		plain, err := s.unlock(old)
		clear(plain)
		if err != nil {
			return err
		}
		stored.EncryptedKey = old.EncryptedKey
	}
	body, err := json.Marshal(stored)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT OR REPLACE INTO settings VALUES(1,?)", string(body))
	return err
}

// Internal status and queue reads do not need to decrypt the API key.
func (s *Service) config() Config {
	stored, err := s.readConfig()
	if err != nil {
		return Config{Provider: openAICompatible, OCRThreshold: 40}
	}
	return stored.Config
}
