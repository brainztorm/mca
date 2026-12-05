package ops

import "golang.org/x/sys/unix"

func exchangeOfflineDirectories(staging, published string) error {
	return unix.Renameat2(unix.AT_FDCWD, staging, unix.AT_FDCWD, published, unix.RENAME_EXCHANGE)
}
