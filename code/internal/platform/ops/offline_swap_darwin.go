package ops

import "golang.org/x/sys/unix"

func exchangeOfflineDirectories(staging, published string) error {
	return unix.RenameatxNp(unix.AT_FDCWD, staging, unix.AT_FDCWD, published, unix.RENAME_SWAP)
}
