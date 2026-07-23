package assets

import (
	"bytes"
	_ "embed"
)

var (
	//go:embed files/avatar.png
	avatar []byte
)

func Avatar() ([]byte, string) {
	return bytes.Clone(avatar), "image/png"
}
