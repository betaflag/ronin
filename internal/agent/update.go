package agent

import (
	"bytes"
	"log"
	"os"

	"github.com/minio/selfupdate"
)

func ApplyUpdate(binary []byte) error {
	err := selfupdate.Apply(bytes.NewReader(binary), selfupdate.Options{})
	if err != nil {
		return err
	}
	log.Println("update applied, exiting for restart...")
	os.Exit(0)
	return nil // unreachable
}
