package address

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"sync/atomic"

	"github.com/btcsuite/btcutil/base58"
	"github.com/ethereum/go-ethereum/crypto"
)

// GenerateKey 生成 ECDSA 私钥
func GenerateKey() (*ecdsa.PrivateKey, error) { return crypto.GenerateKey() }

// PublicKeyToTronAddress 公钥转 TRON 地址
func PublicKeyToTronAddress(pub *ecdsa.PublicKey) string {
	pubBytes := crypto.FromECDSAPub(pub)
	hash := crypto.Keccak256(pubBytes[1:])
	addr20 := hash[12:]
	raw := append([]byte{0x41}, addr20...)
	sum1 := sha256.Sum256(raw)
	sum2 := sha256.Sum256(sum1[:])
	checksum := sum2[:4]
	return base58.Encode(append(raw, checksum...))
}

// HasSameSuffix 是否满足尾号 n 个相同
func HasSameSuffix(addr string, n int) bool {
	if n <= 0 {
		return true
	}
	if len(addr) < n {
		return false
	}
	last := addr[len(addr)-1]
	count := 1
	for i := len(addr) - 2; i >= 0; i-- {
		if addr[i] != last {
			break
		}
		count++
	}
	return count >= n
}

// CountSameSuffixRun 返回结尾连续相同字符的长度
func CountSameSuffixRun(addr string) int {
	if len(addr) == 0 {
		return 0
	}
	last := addr[len(addr)-1]
	count := 1
	for i := len(addr) - 2; i >= 0; i-- {
		if addr[i] != last {
			break
		}
		count++
	}
	return count
}

// SuffixType 返回最后一个字符的类型：digit 或 letter
func SuffixType(addr string) string {
	if len(addr) == 0 {
		return "mixed"
	}
	c := addr[len(addr)-1]
	if c >= '0' && c <= '9' {
		return "digit"
	}
	return "letter"
}

// Worker 生成地址，命中则写入 channel
func Worker(wg *sync.WaitGroup, found chan<- string, privFound chan<- string, counter *uint64, n int) {
	defer wg.Done()
	for {
		priv, err := GenerateKey()
		if err != nil {
			panic(err)
		}
		addr := PublicKeyToTronAddress(&priv.PublicKey)
		atomic.AddUint64(counter, 1)
		if HasSameSuffix(addr, n) {
			privHex := hex.EncodeToString(crypto.FromECDSA(priv))
			found <- addr
			privFound <- privHex
		}
	}
}
