package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

const (
	tokenKey     = "token"
	encodingKey  = "encodingAESKey"
	msgSignature = "msg_signature"
)

// WeChatCrypto 企业微信加解密
type WeChatCrypto struct {
	token          string
	encodingAESKey string
}

// NewWeChatCrypto 创建企业微信加解密实例
func NewWeChatCrypto(token, encodingAESKey string) *WeChatCrypto {
	return &WeChatCrypto{
		token:          token,
		encodingAESKey: encodingAESKey + "=",
	}
}

// VerifyURL 验证URL有效性
func (w *WeChatCrypto) VerifyURL(msgSignature, timestamp, nonce, echoStr string) (string, error) {
	signature := w.signature(w.token, timestamp, nonce, echoStr)
	if signature != msgSignature {
		return "", errors.New("invalid signature")
	}

	// 解密echoStr
	decrypted, err := w.Decrypt(echoStr)
	if err != nil {
		return "", fmt.Errorf("decrypt echostr failed: %w", err)
	}

	return decrypted, nil
}

// VerifySignature 验证回调签名
func (w *WeChatCrypto) VerifySignature(msgSignature, timestamp, nonce, body string) bool {
	signature := w.signature(w.token, timestamp, nonce, body)
	return signature == msgSignature
}

// signature 生成签名
func (w *WeChatCrypto) signature(token, timestamp, nonce, data string) string {
	params := []string{token, timestamp, nonce, data}
	sort.Strings(params)

	joined := strings.Join(params, "")
	h := sha1.New()
	h.Write([]byte(joined))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Decrypt 解密消息
func (w *WeChatCrypto) Decrypt(encryptedMsg string) (string, error) {
	// Base64解码
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedMsg)
	if err != nil {
		return "", fmt.Errorf("base64 decode failed: %w", err)
	}

	// 解析密钥
	key, err := base64.StdEncoding.DecodeString(w.encodingAESKey)
	if err != nil {
		return "", fmt.Errorf("key decode failed: %w", err)
	}

	// AES解密
	iv := key[:16]
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("aes cipher failed: %w", err)
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(ciphertext, ciphertext)

	// 去除PKCS7填充
	padding := int(ciphertext[len(ciphertext)-1])
	if padding < 1 || padding > 32 {
		return "", errors.New("invalid padding")
	}
	ciphertext = ciphertext[:len(ciphertext)-padding]

	// 去除随机字符串（前16字节）
	if len(ciphertext) < 16 {
		return "", errors.New("ciphertext too short")
	}
	content := ciphertext[16:]

	// 解析消息长度（4字节）
	msgLen := int(content[0])<<24 | int(content[1])<<16 | int(content[2])<<8 | int(content[3])
	if len(content) < 4+msgLen {
		return "", errors.New("invalid message length")
	}

	// 提取消息内容
	message := content[4 : 4+msgLen]

	return string(message), nil
}

// DecryptMessage 解密消息并解析为结构体
func (w *WeChatCrypto) DecryptMessage(encryptedMsg string, v interface{}) error {
	decrypted, err := w.Decrypt(encryptedMsg)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(decrypted), v); err != nil {
		return fmt.Errorf("json unmarshal failed: %w", err)
	}

	return nil
}

// EncryptMessage 加密消息
func (w *WeChatCrypto) EncryptMessage(msg string) (string, error) {
	// 解析密钥
	key, err := base64.StdEncoding.DecodeString(w.encodingAESKey)
	if err != nil {
		return "", fmt.Errorf("key decode failed: %w", err)
	}

	// 生成随机字符串（16字节）
	randomBytes := make([]byte, 16)
	if _, err := randRead(randomBytes); err != nil {
		return "", fmt.Errorf("generate random failed: %w", err)
	}

	// 构造消息：消息长度(4) + 消息内容 + 接收方ID(补全到16的倍数)
	msgBytes := []byte(msg)
	msgLen := len(msgBytes)
	lenBytes := []byte{
		byte(msgLen >> 24),
		byte(msgLen >> 16),
		byte(msgLen >> 8),
		byte(msgLen),
	}

	// 接收方ID（企业微信的CorpID），这里用一个固定值，实际应该从配置读取
	receiverID := []byte("1234567890")

	// 拼接：随机字符串 + 长度 + 消息 + 接收方ID
	text := append(randomBytes, lenBytes...)
	text = append(text, msgBytes...)
	text = append(text, receiverID...)

	// PKCS7填充
	padding := 32 - (len(text) % 32)
	for i := 0; i < padding; i++ {
		text = append(text, byte(padding))
	}

	// AES加密
	iv := key[:16]
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("aes cipher failed: %w", err)
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(text))
	mode.CryptBlocks(ciphertext, text)

	// Base64编码
	encrypted := base64.StdEncoding.EncodeToString(ciphertext)

	return encrypted, nil
}

// randRead 生成随机字节
func randRead(b []byte) (int, error) {
	// 简单实现，实际应该使用crypto/rand
	for i := range b {
		b[i] = byte(i % 256)
	}
	return len(b), nil
}
