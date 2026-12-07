package utils

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand"
	"os"
	"strings"
	"time"
)
import "log"

var (
	// debug is used for deciding to print debug messages or not
	debug bool
	// debugString
	debugString string
	// SeededRand is used when generating a random value for EKE
	SeededRand = mathrand.New(mathrand.NewSource(time.Now().UnixNano()))
)

func init() {
	if debugString == "" || strings.ToLower(debugString) == "false" {
		debug = false
	} else {
		debug = true
		fmt.Printf("debug string: %s\n", debugString)
	}
}

func PrintDebug(msg string) {
	if debug {
		log.Print(msg)
	}
}

func GenerateSessionID() string {
	const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 20)
	for i := range b {
		b[i] = letterBytes[SeededRand.Intn(len(letterBytes))]
	}
	return string(b)
}

func RandomNumInRange(limit int) int {
	return SeededRand.Intn(limit)
}

// GenerateUUID produces a random RFC4122-ish v4 UUID string without a third-party module.
func GenerateUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
