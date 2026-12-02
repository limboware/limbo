//go:build linux

package epoll

import (
	"syscall"
)

const (
	EPOLLIN      = 0x001
	EPOLLOUT     = 0x004
	EPOLLERR     = 0x008
	EPOLLHUP     = 0x010
	EPOLLRDHUP   = 0x2000
	EPOLLET      = 1 << 31
	EPOLLONESHOT = 1 << 30

	EPOLL_CTL_ADD = 1
	EPOLL_CTL_DEL = 2
	EPOLL_CTL_MOD = 3
)

func Create1(flags int, fd *int) syscall.Errno {
	f, _, errn := syscall.Syscall(syscall.SYS_EPOLL_CREATE1, uintptr(flags), uintptr(0), uintptr(0))

	if errn != 0 {
		return errn
	}

	*fd = int(f)

	return syscall.F_OK
}

func Ctl(epfd, op, fd int, event uintptr) syscall.Errno {
	_, _, errn := syscall.Syscall6(syscall.SYS_EPOLL_CTL, uintptr(epfd), uintptr(op), uintptr(fd), event, 0, 0)
	return errn
}

// EpollWait is wait for an I/O event on an epoll file descriptor (see: man page of epoll_wait) 
func Wait(epfd, msec int, events uintptr, max int) int {
	n, _, _ := syscall.Syscall6(syscall.SYS_EPOLL_WAIT, uintptr(epfd), events, uintptr(max), uintptr(msec), 0, 0)
	return int(n)
}

func Close(fd int) {
	syscall.Close(fd)
}
