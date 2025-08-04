//go:build amd64
// +build amd64

package sftp_server_binary

import (
	_ "embed"
)

//go:embed bin/ssh2incus-sftp-server-amd64.gz
var amd64Bytes []byte

func init() {
	if len(amd64Bytes) == 0 {
		panic("amd64Bytes is empty")
	}

	binBytes = amd64Bytes
}
