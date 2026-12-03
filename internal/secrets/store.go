package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type disk struct {
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}
type Vault struct {
	path   string
	mu     sync.RWMutex
	key    []byte
	salt   []byte
	values map[string]string
}

func New(home string) *Vault {
	return &Vault{path: filepath.Join(home, "secrets.vault"), values: map[string]string{}}
}
func derive(password string, salt []byte) []byte {
	k := sha256.Sum256(append([]byte(password), salt...))
	for i := 0; i < 200000; i++ {
		k = sha256.Sum256(k[:])
	}
	return k[:]
}
func (v *Vault) Unlock(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("master password must be at least 8 characters")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	b, e := os.ReadFile(v.path)
	if os.IsNotExist(e) {
		salt := make([]byte, 16)
		if _, e = rand.Read(salt); e != nil {
			return e
		}
		v.salt = salt
		v.key = derive(password, salt)
		v.values = map[string]string{}
		return v.persist()
	}
	if e != nil {
		return e
	}
	var d disk
	if e = json.Unmarshal(b, &d); e != nil {
		return e
	}
	salt, e := base64.StdEncoding.DecodeString(d.Salt)
	if e != nil {
		return e
	}
	nonce, e := base64.StdEncoding.DecodeString(d.Nonce)
	if e != nil {
		return e
	}
	ct, e := base64.StdEncoding.DecodeString(d.Ciphertext)
	if e != nil {
		return e
	}
	key := derive(password, salt)
	block, e := aes.NewCipher(key)
	if e != nil {
		return e
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return e
	}
	plain, e := g.Open(nil, nonce, ct, nil)
	if e != nil {
		return fmt.Errorf("invalid master password")
	}
	if e = json.Unmarshal(plain, &v.values); e != nil {
		return e
	}
	v.salt = salt
	v.key = key
	return nil
}
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()
	for i := range v.key {
		v.key[i] = 0
	}
	v.key = nil
	v.values = nil
}
func (v *Vault) Unlocked() bool { v.mu.RLock(); defer v.mu.RUnlock(); return len(v.key) > 0 }
func (v *Vault) Names() []string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	out := make([]string, 0, len(v.values))
	for k := range v.values {
		out = append(out, k)
	}
	return out
}
func (v *Vault) Get(name string) (string, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if len(v.key) == 0 {
		return "", fmt.Errorf("secret vault is locked")
	}
	x, ok := v.values[name]
	if !ok {
		return "", fmt.Errorf("secret %q not found", name)
	}
	return x, nil
}
func (v *Vault) Set(name, value string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.key) == 0 {
		return fmt.Errorf("secret vault is locked")
	}
	if name == "" || value == "" {
		return fmt.Errorf("secret name and value are required")
	}
	v.values[name] = value
	return v.persist()
}
func (v *Vault) Delete(name string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.key) == 0 {
		return fmt.Errorf("secret vault is locked")
	}
	delete(v.values, name)
	return v.persist()
}
func (v *Vault) persist() error {
	block, e := aes.NewCipher(v.key)
	if e != nil {
		return e
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return e
	}
	nonce := make([]byte, g.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return e
	}
	plain, _ := json.Marshal(v.values)
	d := disk{Salt: base64.StdEncoding.EncodeToString(v.salt), Nonce: base64.StdEncoding.EncodeToString(nonce), Ciphertext: base64.StdEncoding.EncodeToString(g.Seal(nil, nonce, plain, nil))}
	b, _ := json.Marshal(d)
	if e = os.MkdirAll(filepath.Dir(v.path), 0700); e != nil {
		return e
	}
	return os.WriteFile(v.path, b, 0600)
}
