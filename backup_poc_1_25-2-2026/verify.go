package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
)

// verifyPackfile verifies the integrity of the packfile.
// When gzip is enabled (config.UseGzip), it reads through the gzip wrapper
// so the PACK header check and SHA-256 are computed on the decompressed data.
func verifyPackfile(config *Config) error {
	filename := config.PackFileName
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open packfile: %w", err)
	}
	defer file.Close()

	// Always report on-disk (possibly compressed) file size
	stat, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat packfile: %w", err)
	}
	if config.UseGzip {
		log.Printf("Compressed packfile size: %d bytes (%.2f MB)\n", stat.Size(), float64(stat.Size())/1024/1024)
	} else {
		log.Printf("Packfile size: %d bytes (%.2f MB)\n", stat.Size(), float64(stat.Size())/1024/1024)
	}

	// Set up reader — decompress if needed
	var reader io.Reader = file
	if config.UseGzip {
		gz, err := gzip.NewReader(file)
		if err != nil {
			return fmt.Errorf("failed to open gzip packfile: %w", err)
		}
		defer gz.Close()
		reader = gz
	}

	// Use TeeReader to hash as we read — single pass, works for both gzip and raw
	hash := sha256.New()
	tee := io.TeeReader(reader, hash)

	// Read and verify PACK magic header (12 bytes: "PACK" + version + object count)
	header := make([]byte, 12)
	if _, err := io.ReadFull(tee, header); err != nil {
		return fmt.Errorf("failed to read packfile header: %w", err)
	}

	if string(header[:4]) != "PACK" {
		return fmt.Errorf("invalid packfile: missing PACK signature")
	}

	// Drain remaining bytes through the tee so the full checksum is computed
	if _, err := io.Copy(io.Discard, tee); err != nil {
		return fmt.Errorf("failed to calculate checksum: %w", err)
	}

	checksum := hex.EncodeToString(hash.Sum(nil))
	log.Printf("SHA-256: %s\n", checksum)

	return nil
}
