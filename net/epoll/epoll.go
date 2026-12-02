//go:build linux

package epoll

import (
	"syscall"
	"unsafe"
)

const INVALID_EPOLL Epoll = 0

type Epoll int

func MakeEpoll1(flags int) Epoll {
	fd := 0

	if err := Create1(flags, &fd); err != 0 {
		return 0
	}

	return Epoll(fd)
}

func (x Epoll) Add(fd int, event *Event) syscall.Errno {
	return x.Ctl(fd, EPOLL_CTL_ADD, event)
}

func (x Epoll) Mod(fd int, event *Event) syscall.Errno {
	return x.Ctl(fd, EPOLL_CTL_MOD, event)
}

func (x Epoll) Del(fd int, event *Event) syscall.Errno {
	return x.Ctl(fd, EPOLL_CTL_DEL, event)
}

func (x Epoll) Ctl(fd, op int, event *Event) syscall.Errno {
	return Ctl(x.Int(), op, fd, uintptr(event.Pointer()))
}

func (x Epoll) Wait(timeout int, events []Event, len int) int {
	return Wait(x.Int(), timeout, uintptr(unsafe.Pointer(&events[0])), len)
}

func (x Epoll) Int() int {
	return (int)(x)
}

func (x Epoll) Close() {
	Close(x.Int())
}
