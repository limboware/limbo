package socket

import (
	"syscall"
)

func CreateSocket(domain, typ, proto uintptr, fd *int) syscall.Errno {
	r0, _, e1 := syscall.RawSyscall(syscall.SYS_SOCKET, domain, typ, proto)

	if e1 == syscall.F_OK {
		*fd = int(r0)
	}

	return e1
}

func GetOpt(socket, level, name, v, vsize uintptr) syscall.Errno {
	_, _, e1 := syscall.Syscall6(syscall.SYS_GETSOCKOPT, socket, level, name, v, vsize, 0)
	return e1
}

func SetOpt(socket, level, name, v, vsize uintptr) syscall.Errno {
	_, _, e1 := syscall.Syscall6(syscall.SYS_SETSOCKOPT, socket, level, name, v, vsize, 0)
	return e1
}

func Accep4(socket, addr uintptr, addrlen uintptr, flags uintptr, fd *int) syscall.Errno {
	r0, _, e1 := syscall.Syscall6(syscall.SYS_ACCEPT4, socket, addr, addrlen, flags, 0, 0)

	if e1 == syscall.F_OK {
		*fd = int(r0)
	}

	return e1
}

func Bind(socket, addr, addrlen uintptr) syscall.Errno {
	_, _, e1 := syscall.Syscall(syscall.SYS_BIND, socket, addr, addrlen)

	return e1
}

func Connect(socket, addr, addrlen uintptr) syscall.Errno {
	_, _, e1 := syscall.Syscall(syscall.SYS_CONNECT, socket, addr, addrlen)
	return e1
}

func Listen(socket, n uintptr) syscall.Errno {
	_, _, e1 := syscall.Syscall(syscall.SYS_LISTEN, socket, n, 0)
	return e1
}
