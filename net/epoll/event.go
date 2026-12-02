//go:build linux

package epoll

import "unsafe"

type Event byte

func (x *Event) Events() *byte {
	return x.Closer()
}

func (x *Event) Data(offset int) *byte {
	return (*byte)(unsafe.Add(x.Pointer(), offset))
}

func (x *Event) Closer() *byte {
	return (*byte)(x)
}

func (x *Event) Pointer() unsafe.Pointer {
	return unsafe.Pointer(x.Closer())
}
