package main

import (
	"log"
	"os"
)

// cleanup removes temporary files after backup/restore
func cleanup(config *Config) {
	// Remove packfile
	if err := os.Remove(config.PackFileName); err != nil {
		log.Printf("Warning: failed to remove %s: %v\n", config.PackFileName, err)
	} else {
		log.Printf("Removed %s\n", config.PackFileName)
	}

	// Remove restore directory
	if err := os.RemoveAll(config.RestoreDir); err != nil {
		log.Printf("Warning: failed to remove %s: %v\n", config.RestoreDir, err)
	} else {
		log.Printf("Removed %s\n", config.RestoreDir)
	}
}
