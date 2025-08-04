//go:build arm64
// +build arm64

package sftp_server_binary

import (
	_ "embed"
)

//go:embed bin/ssh2incus-sftp-server-arm64.gz
var arm64Bytes []byte

func init() {
	if len(arm64Bytes) == 0 {
		panic("arm64Bytes is empty")
	}

	binBytes = arm64Bytes
}
