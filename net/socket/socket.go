//go:build linux

package socket

import (
	"syscall"
	"unsafe"
)

const INVALID_SOCKET = Socket(0)

type Socket int

func MakeSocket(domain int, typ int, proto int, buff *Socket) error {
	fd, err := syscall.Socket(domain, typ, proto)

	if err != nil {
		*buff = INVALID_SOCKET
		return err
	}

	*buff = Socket(fd)

	return nil
}

func (x Socket) Bind(addr *byte, addrlen uint32) syscall.Errno {
	return Bind(uintptr(x.Int()), uintptr(unsafe.Pointer(addr)), uintptr(addrlen))
}

func (x Socket) Listen(n int) syscall.Errno {
	return Listen(uintptr(x.Int()), uintptr(n))
}

func (x Socket) Accept(addr *byte, addrlen *uint32, fd *int) syscall.Errno {
	return x.Accept4(addr, addrlen, 0, fd)
}

func (x Socket) Accept4(addr *byte, addrlen *uint32, flags int, fd *int) syscall.Errno {
	return Accep4(uintptr(x.Int()), uintptr(unsafe.Pointer(addr)), uintptr(unsafe.Pointer(addrlen)), uintptr(flags), fd)
}

func (x Socket) Connect(addr *byte, addrlen uint32) error {
	return Connect(uintptr(x.Int()), uintptr(unsafe.Pointer(addr)), uintptr(addrlen))
}

func (x Socket) SetOptInt(level int, opt int, value int32) error {
	return SetOpt(uintptr(x.Int()), uintptr(level), uintptr(opt), uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
}

func (x Socket) SetOptByte(level int, opt int, value byte) error {
	return SetOpt(uintptr(x.Int()), uintptr(level), uintptr(opt), uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
}

func (x Socket) SetOptString(level int, opt int, value string) error {
	var p unsafe.Pointer
	if len(value) > 0 {
		p = unsafe.Pointer(&[]byte(value)[0])
	}

	return SetOpt(uintptr(x.Int()), uintptr(level), uintptr(opt), uintptr(p), uintptr(len(value)))
}

func (x Socket) GetOptInt(level, opt int, buff *int32) syscall.Errno {
	size := uint32(unsafe.Sizeof(*buff))
	return GetOpt(uintptr(x.Int()), uintptr(level), uintptr(opt), uintptr(unsafe.Pointer(buff)), uintptr(unsafe.Pointer(&size)))
}

func (x Socket) GetOptByte(level, opt int, buff *byte) syscall.Errno {
	size := uint32(unsafe.Sizeof(*buff))
	return GetOpt(uintptr(x.Int()), uintptr(level), uintptr(opt), uintptr(unsafe.Pointer(buff)), uintptr(unsafe.Pointer(&size)))
}

func (x Socket) Invalid() bool {
	return x <= 0
}

func (x Socket) Int() int {
	return (int)(x)
}
