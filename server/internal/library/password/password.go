// Package password 实现与 @better-auth/utils 完全一致的密码哈希,
// 让 Go 后端可以直接校验旧库中已有的 scrypt 哈希,不需要强制重置。
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/scrypt"
	"golang.org/x/text/unicode/norm"
)

// 参数与 node:crypto scrypt 的 better-auth 实现保持一致。
const (
	scryptN     = 16384
	scryptR     = 16
	scryptP     = 1
	scryptDKLen = 64
	saltBytes   = 16
)

// Verify 校验 plain 是否匹配 hash。hash 格式为 "saltHex:keyHex"。
func Verify(hash, plain string) (bool, error) {
	saltHex, keyHex, ok := strings.Cut(hash, ":")
	if !ok || saltHex == "" || keyHex == "" {
		return false, errors.New("密码哈希格式无效")
	}
	if _, err := hex.DecodeString(keyHex); err != nil {
		return false, fmt.Errorf("密码哈希格式无效: %w", err)
	}
	key, err := derive(plain, saltHex)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(key)), []byte(keyHex)) == 1, nil
}

// Hash 生成新的哈希,格式与旧实现一致,旧系统也能校验。
func Hash(plain string) (string, error) {
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("生成盐失败: %w", err)
	}
	saltHex := hex.EncodeToString(salt)
	key, err := derive(plain, saltHex)
	if err != nil {
		return "", err
	}
	return saltHex + ":" + hex.EncodeToString(key), nil
}

func derive(plain, saltHex string) ([]byte, error) {
	// better-auth 先做 NFKC 归一,再做 scrypt;盐按 UTF-8 字符串参与运算。
	normalized := norm.NFKC.String(plain)
	key, err := scrypt.Key([]byte(normalized), []byte(saltHex), scryptN, scryptR, scryptP, scryptDKLen)
	if err != nil {
		return nil, fmt.Errorf("scrypt 计算失败: %w", err)
	}
	return key, nil
}
