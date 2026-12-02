//go:build linux

package socket

import (
	"encoding/binary"
)

type Len uint32

func (x Len) Closer() uint32 {
	return (uint32)(x)
}

// sockaddr_in (16)

type AddrIn [16]byte

func (x *AddrIn) PutFamily(v uint16) {
	binary.LittleEndian.PutUint16(x[0:], v)
}

func (x *AddrIn) PutPort(v uint16) {
	binary.BigEndian.PutUint16(x[2:], v)
}

func (x *AddrIn) PutAddr(v [4]byte) {
	copy(x[4:8], v[:])
}

func (x *AddrIn) Family() uint16 {
	return binary.LittleEndian.Uint16(x[0:])
}

func (x *AddrIn) Port() uint16 {
	return binary.BigEndian.Uint16(x[2:])
}

func (x *AddrIn) Addr() [4]byte {
	return ([4]byte)(x[4:8])
}

func (x *AddrIn) Len() Len {
	return Len(len(x))
}
