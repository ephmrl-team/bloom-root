package crypto

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	mediaMagic             = "BLM1"
	mediaVersion      byte = 1
	mediaHeaderLen         = 36
	mediaChunkTagLen       = 28
	mediaAADPrefix         = "bloom:media:v1:"
	maxMediaChunkSize      = 4 << 20
)

func mediaChunkAAD(fileID []byte, chunkIndex uint32, final bool, chunkSize uint32, plainSize uint64) []byte {
	aad := make([]byte, 0, len(mediaAADPrefix)+16+4+1+4+8)
	aad = append(aad, mediaAADPrefix...)
	aad = append(aad, fileID...)
	var buffer [17]byte
	binary.BigEndian.PutUint32(buffer[0:4], chunkIndex)
	if final {
		buffer[4] = 1
	}
	binary.BigEndian.PutUint32(buffer[5:9], chunkSize)
	binary.BigEndian.PutUint64(buffer[9:17], plainSize)
	aad = append(aad, buffer[:]...)
	return aad
}

func MediaEncryptedSize(plainSize int64, chunkSize int) int64 {
	if plainSize <= 0 || chunkSize <= 0 {
		return 0
	}
	chunks := (plainSize + int64(chunkSize) - 1) / int64(chunkSize)
	return mediaHeaderLen + plainSize + chunks*mediaChunkTagLen
}

func validateMediaCrypto(fileID, fileKey []byte, chunkSize int) error {
	if len(fileID) != 16 {
		return errors.New("invalid media file id length")
	}
	if len(fileKey) != 32 {
		return errors.New("invalid media file key length")
	}
	if chunkSize <= 0 || chunkSize > maxMediaChunkSize {
		return errors.New("invalid media chunk size")
	}
	return nil
}

func EncryptMediaFile(srcPath, dstPath string, fileID, fileKey []byte, chunkSize int) (int64, error) {
	if err := validateMediaCrypto(fileID, fileKey, chunkSize); err != nil {
		return 0, err
	}

	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return 0, err
	}
	if !srcInfo.Mode().IsRegular() {
		return 0, errors.New("media source is not a regular file")
	}
	plainSize := srcInfo.Size()
	if plainSize <= 0 {
		return 0, errors.New("media source is empty")
	}

	src, err := os.Open(srcPath)
	if err != nil {
		return 0, err
	}
	defer src.Close()

	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}

	cleanup := true
	defer func() {
		_ = dst.Close()
		if cleanup {
			_ = os.Remove(dstPath)
		}
	}()

	header := make([]byte, mediaHeaderLen)
	copy(header[0:4], mediaMagic)
	header[4] = mediaVersion
	binary.BigEndian.PutUint32(header[8:12], uint32(chunkSize))
	binary.BigEndian.PutUint64(header[12:20], uint64(plainSize))
	copy(header[20:36], fileID)

	if _, err := dst.Write(header); err != nil {
		return 0, err
	}

	buffer := make([]byte, chunkSize)
	defer Zero(buffer)

	remaining := plainSize
	var chunkIndex uint32
	written := int64(mediaHeaderLen)
	for remaining > 0 {
		chunkLen := int64(chunkSize)
		if remaining < chunkLen {
			chunkLen = remaining
		}
		chunk := buffer[:chunkLen]
		if _, err := io.ReadFull(src, chunk); err != nil {
			return 0, err
		}

		final := remaining == chunkLen
		aad := mediaChunkAAD(fileID, chunkIndex, final, uint32(chunkSize), uint64(plainSize))
		encrypted, err := Encrypt(fileKey, chunk, aad)
		if err != nil {
			return 0, err
		}
		if _, err := dst.Write(encrypted); err != nil {
			return 0, err
		}
		written += int64(len(encrypted))
		Zero(encrypted)
		Zero(chunk)

		remaining -= chunkLen
		chunkIndex++
	}

	var extra [1]byte
	if n, err := src.Read(extra[:]); n > 0 || (err != nil && !errors.Is(err, io.EOF)) {
		return 0, errors.New("media source changed during encryption")
	}

	if err := dst.Sync(); err != nil {
		return 0, err
	}
	if err := dst.Close(); err != nil {
		return 0, err
	}
	cleanup = false

	return written, nil
}

func DecryptMediaStream(reader io.Reader, writer io.Writer, fileID, fileKey []byte, expectedPlainSize int64, expectedChunkSize int) (int64, error) {
	if err := validateMediaCrypto(fileID, fileKey, expectedChunkSize); err != nil {
		return 0, err
	}
	if expectedPlainSize <= 0 {
		return 0, errors.New("invalid media plain size")
	}

	header := make([]byte, mediaHeaderLen)
	if _, err := io.ReadFull(reader, header); err != nil {
		return 0, fmt.Errorf("media header read failed: %w", err)
	}
	if string(header[0:4]) != mediaMagic {
		return 0, errors.New("invalid media magic")
	}
	if header[4] != mediaVersion {
		return 0, errors.New("unsupported media version")
	}
	if header[5] != 0 || header[6] != 0 || header[7] != 0 {
		return 0, errors.New("invalid media header")
	}
	chunkSize := int(binary.BigEndian.Uint32(header[8:12]))
	plainSize := int64(binary.BigEndian.Uint64(header[12:20]))
	if chunkSize != expectedChunkSize {
		return 0, errors.New("media chunk size mismatch")
	}
	if plainSize != expectedPlainSize {
		return 0, errors.New("media size mismatch")
	}
	if !bytes.Equal(header[20:36], fileID) {
		return 0, errors.New("media file id mismatch")
	}

	remaining := plainSize
	var chunkIndex uint32
	var written int64
	for remaining > 0 {
		chunkLen := int64(chunkSize)
		if remaining < chunkLen {
			chunkLen = remaining
		}

		encrypted := make([]byte, chunkLen+mediaChunkTagLen)
		if _, err := io.ReadFull(reader, encrypted); err != nil {
			return 0, fmt.Errorf("media chunk read failed: %w", err)
		}

		final := remaining == chunkLen
		aad := mediaChunkAAD(fileID, chunkIndex, final, uint32(chunkSize), uint64(plainSize))
		plain, err := Decrypt(fileKey, encrypted, aad)
		if err != nil {
			return 0, fmt.Errorf("media chunk decrypt failed: %w", err)
		}
		if int64(len(plain)) != chunkLen {
			Zero(plain)
			return 0, errors.New("invalid media chunk size")
		}

		if _, err := writer.Write(plain); err != nil {
			Zero(plain)
			return 0, err
		}
		Zero(plain)
		Zero(encrypted)

		written += chunkLen
		remaining -= chunkLen
		chunkIndex++
	}

	extra, err := io.ReadAll(io.LimitReader(reader, 1))
	if err != nil {
		return 0, err
	}
	if len(extra) > 0 {
		return 0, errors.New("trailing media data")
	}

	return written, nil
}
