//go:build !unix && !windows

package app

func termWidth() int {
	return 0
}
