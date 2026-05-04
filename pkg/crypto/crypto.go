package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// KeyPair ECDSA 密钥对
type KeyPair struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  []byte // 未压缩格式：04 || x || y
}

// GenerateKeyPair 生成新密钥对
func GenerateKeyPair() (*KeyPair, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	pub := elliptic.Marshal(priv.PublicKey.Curve, priv.PublicKey.X, priv.PublicKey.Y)
	return &KeyPair{PrivateKey: priv, PublicKey: pub}, nil
}

// Address 从公钥生成地址（SHA256 前 20 字节，Hex 编码）
func Address(pubKey []byte) string {
	h := sha256.Sum256(pubKey)
	return hex.EncodeToString(h[:20])
}

// Sign 签名消息
func Sign(kp *KeyPair, msg []byte) ([]byte, error) {
	hash := sha256.Sum256(msg)
	r, s, err := ecdsa.Sign(rand.Reader, kp.PrivateKey, hash[:])
	if err != nil {
		return nil, err
	}
	return append(r.Bytes(), s.Bytes()...), nil
}

// Verify 验证签名
func Verify(pubKey, msg, sig []byte) bool {
	hash := sha256.Sum256(msg)
	x, y := elliptic.Unmarshal(elliptic.P256(), pubKey)
	if x == nil {
		return false
	}
	r := new(big.Int).SetBytes(sig[:len(sig)/2])
	s := new(big.Int).SetBytes(sig[len(sig)/2:])
	return ecdsa.Verify(&ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}, hash[:], r, s)
}

// Hash256 双 SHA256
func Hash256(data []byte) []byte {
	h := sha256.Sum256(data)
	h2 := sha256.Sum256(h[:])
	return h2[:]
}

// Hash160 SHA256 → RIPEMD160（简化：直接返回 SHA256 前 20 字节）
func Hash160(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:20]
}
