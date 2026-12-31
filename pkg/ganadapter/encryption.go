package ganadapter

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

type IEncrypter interface {
	Encrypt(plainText []byte) []byte
	Decrypt(cipherText []byte) []byte
}

type GanEncryption struct {
	IEncrypter
	block cipher.Block
	iv    []byte
}

func NewGanEncryption(key []byte, iv []byte, salt []byte) (*GanEncryption, error) {
	if len(key) != 16 {
		return nil, errors.New("Key must be 16 bytes")
	}

	if len(iv) != 16 {
		return nil, errors.New("IV must be 16 bytes")
	}

	if len(salt) != 6 {
		return nil, errors.New("Salt must be 6 bytes")
	}

	saltedKey := make([]byte, len(key))
	copy(saltedKey, key)
	saltedIv := make([]byte, len(iv))
	copy(saltedIv, iv)
	for i, saltByte := range salt {
		// to get the same behavior we need to cast the bytes to ints to prevent overflow. Otherwise, an overflowed value will be 1 less than an int clamped with modulo
		saltedKey[i] = byte((int(saltedKey[i]) + int(saltByte)) % 0xFF)
		saltedIv[i] = byte((int(saltedIv[i]) + int(saltByte)) % 0xFF)
	}

	block, err := aes.NewCipher(saltedKey)
	if err != nil {
		return nil, err
	}

	return &GanEncryption{
		block: block,
		iv:    saltedIv,
	}, nil
}

func (e *GanEncryption) decryptChunk(buffer []byte, offset int) {
	chunk := buffer[offset : offset+e.block.BlockSize()]
	e.block.Decrypt(chunk, chunk)
	for i := range chunk {
		chunk[i] ^= e.iv[i]
	}
}

func (e *GanEncryption) Decrypt(cipherText []byte) []byte {
	blockSize := e.block.BlockSize()
	buffer := make([]byte, len(cipherText))
	copy(buffer, cipherText)

	if len(cipherText) > blockSize {
		// decrypt the last 16 bytes
		e.decryptChunk(buffer, len(cipherText)-blockSize)
	}

	e.decryptChunk(buffer, 0)

	return buffer
}

func (e *GanEncryption) encryptChunk(buffer []byte, offset int) {
	chunk := buffer[offset : offset+e.block.BlockSize()]
	for i := range chunk {
		chunk[i] ^= e.iv[i]
	}
	e.block.Encrypt(chunk, chunk)
}

func (e *GanEncryption) Encrypt(plainText []byte) []byte {
	blockSize := e.block.BlockSize()
	buffer := make([]byte, len(plainText))
	copy(buffer, plainText)

	e.encryptChunk(buffer, 0)

	if len(plainText) > blockSize {
		e.encryptChunk(buffer, len(plainText)-blockSize)
	}

	return buffer
}
