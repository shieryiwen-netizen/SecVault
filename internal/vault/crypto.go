// Package vault 提供加密存储、条目模型、审计、密码工具与 Excel/CSV 导入导出。
// 文件格式（vault.enc, JSON）:
// {"version":1,"kdf":{"algo":"PBKDF2-HMAC-SHA256","iterations":600000,"salt":"b64"},
//  "nonce":"b64","ciphertext":"b64"}
// GCM 自带认证标签：密码错误或文件被篡改时解密必然失败。
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/pbkdf2"
)

const (
	KDFAlgo       = "PBKDF2-HMAC-SHA256"
	KDFIterations = 600000
	SaltBytes     = 16
	NonceBytes    = 12
	FileVersion   = 1
)

// ErrAuth 主密码错误、文件损坏或被篡改。
var ErrAuth = errors.New("主密码错误，或文件已损坏/被篡改")

type kdfInfo struct {
	Algo       string `json:"algo"`
	Iterations int    `json:"iterations"`
	Salt       string `json:"salt"`
}

type envelope struct {
	Version    int     `json:"version"`
	KDF        kdfInfo `json:"kdf"`
	Nonce      string  `json:"nonce"`
	Ciphertext string  `json:"ciphertext"`
}

// DeriveKey 从主密码派生 32 字节 AES 密钥。
func DeriveKey(password string, salt []byte, iterations int) []byte {
	return pbkdf2.Key([]byte(password), salt, iterations, 32, sha256.New)
}

func encrypt(key, plaintext []byte) (nonce, ciphertext []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, NonceBytes)
	if _, err = rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	aad := fmt.Appendf(nil, "%d", FileVersion)
	ct := gcm.Seal(nil, nonce, plaintext, aad)
	return nonce, ct, nil
}

func decrypt(key, nonce, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	aad := fmt.Appendf(nil, "%d", FileVersion)
	return gcm.Open(nil, nonce, ciphertext, aad)
}

// SaveVault 加密明文 JSON 并原子写入 path（先写 tmp 再 rename）。
func SaveVault(path, password string, plaintext []byte) error {
	salt := make([]byte, SaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	key := DeriveKey(password, salt, KDFIterations)
	defer zero(key)
	nonce, ct, err := encrypt(key, plaintext)
	if err != nil {
		return err
	}
	env := envelope{
		Version: FileVersion,
		KDF: kdfInfo{
			Algo:       KDFAlgo,
			Iterations: KDFIterations,
			Salt:       base64.StdEncoding.EncodeToString(salt),
		},
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(ct),
	}
	raw, err := json.Marshal(env)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadVault 读取并解密，密码错误返回 ErrAuth。
func LoadVault(path, password string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("%w: 文件不是有效的保险库格式", ErrAuth)
	}
	if env.Version != FileVersion || env.KDF.Algo != KDFAlgo {
		return nil, errors.New("不支持的文件版本或 KDF 算法")
	}
	salt, err := base64.StdEncoding.DecodeString(env.KDF.Salt)
	if err != nil {
		return nil, fmt.Errorf("%w: 文件字段损坏（salt）", ErrAuth)
	}
	nonce, err := base64.StdEncoding.DecodeString(env.Nonce)
	if err != nil {
		return nil, fmt.Errorf("%w: 文件字段损坏（nonce）", ErrAuth)
	}
	ct, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: 文件字段损坏（ciphertext）", ErrAuth)
	}
	key := DeriveKey(password, salt, env.KDF.Iterations)
	defer zero(key)
	plain, err := decrypt(key, nonce, ct)
	if err != nil {
		return nil, ErrAuth
	}
	return plain, nil
}

func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// VaultExists 判断保险库文件是否已存在。
func VaultExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DefaultDataPath 数据目录：%LOCALAPPDATA%\SecVault\vault.enc。
func DefaultDataPath() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.Getenv("USERPROFILE")
	}
	dir := filepath.Join(base, "SecVault")
	_ = os.MkdirAll(dir, 0700)
	return filepath.Join(dir, "vault.enc")
}
