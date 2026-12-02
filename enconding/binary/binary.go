package binary

import (
	"unsafe"
)

type Endian struct{}

var EndianInstance Endian

func (x Endian) Uint(v *byte) uint {
	return *(*uint)(unsafe.Pointer(v))
}

func (x Endian) Uint8(v *byte) uint8 {
	return *(*uint8)(unsafe.Pointer(v))
}

func (x Endian) Uint16(v *byte) uint16 {
	return *(*uint16)(unsafe.Pointer(v))
}

func (x Endian) Uint32(v *byte) uint32 {
	return *(*uint32)(unsafe.Pointer(v))
}

func (x Endian) Uint64(v *byte) uint64 {
	return *(*uint64)(unsafe.Pointer(v))
}

func (x Endian) PutUint16(container *byte, v uint16) {
	*(*uint16)(unsafe.Pointer(container)) = v
}

func (x Endian) PutUint32(container *byte, v uint32) {
	*(*uint32)(unsafe.Pointer(container)) = v
}

func (x Endian) PutUint64(container *byte, v uint64) {
	*(*uint64)(unsafe.Pointer(container)) = v
}

type LittleEndian struct{}

var LittleEndianInstance LittleEndian

func (x LittleEndian) Uint(v *byte, size int) uint {
	switch size {
	case 8:
		return uint(x.Uint64(v))

	case 4:
		return uint(x.Uint32(v))

	case 2:
		return uint(x.Uint16(v))

	default:
		return uint(x.Uint8(v))
	}
}

func (x LittleEndian) Uint8(v *byte) uint8 {
	return uint8(*v)
}

func (x LittleEndian) Uint16(v *byte) uint16 {
	return uint16(*v) | uint16(*(*byte)(unsafe.Add(unsafe.Pointer(v), 1)))<<8
}

func (x LittleEndian) Uint32(v *byte) uint32 {
	return uint32(*v) | uint32(*(*byte)(unsafe.Add(unsafe.Pointer(v), 1)))<<8 | uint32(*(*byte)(unsafe.Add(unsafe.Pointer(v), 2)))<<16 | uint32(*(*byte)(unsafe.Add(unsafe.Pointer(v), 3)))<<24
}

func (x LittleEndian) Uint64(v *byte) uint64 {
	return uint64(*v) |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 1)))<<8 |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 2)))<<16 |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 3)))<<24 |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 4)))<<32 |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 5)))<<40 |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 6)))<<48 |
		uint64(*(*byte)(unsafe.Add(unsafe.Pointer(v), 7)))<<56
}

type BigEndian struct{}

var BigEndianInstance BigEndian

func (x BigEndian) Uint(v *byte, size int) uint {
	switch size {
	case 8:
		return uint(x.Uint64(v))

	case 4:
		return uint(x.Uint32(v))

	case 2:
		return uint(x.Uint16(v))

	default:
		return uint(x.Uint8(v))
	}
}

func (x BigEndian) Uint8(v *byte) uint8 {
	return uint8(*v)
}

func (x BigEndian) Uint16(v *byte) uint16 {
	return uint16(*(*byte)(unsafe.Add(unsafe.Pointer(v), 1))) | uint16(*v)<<8
}

func (x BigEndian) Uint32(v *byte) uint32 {
	return uint32(x.Uint16((*byte)(unsafe.Add(unsafe.Pointer(v), 2)))) | uint32(x.Uint16(v))<<16
}

func (x BigEndian) Uint64(v *byte) uint64 {
	return uint64(x.Uint32((*byte)(unsafe.Add(unsafe.Pointer(v), 4)))) | uint64(x.Uint32(v))<<32
}

func (x BigEndian) PutUint16(container *byte, v uint16) {
	*(*byte)(unsafe.Pointer(container)) = byte(v >> 8)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 1)) = byte(v)
}

func (x BigEndian) PutUint32(container *byte, v uint32) {
	*(*byte)(unsafe.Pointer(container)) = byte(v >> 24)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 1)) = byte(v >> 16)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 2)) = byte(v >> 8)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 3)) = byte(v)
}

func (x BigEndian) PutUint64(container *byte, v uint64) {
	*(*byte)(unsafe.Pointer(container)) = byte(v >> 56)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 1)) = byte(v >> 48)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 2)) = byte(v >> 40)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 3)) = byte(v >> 32)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 4)) = byte(v >> 24)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 5)) = byte(v >> 16)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 6)) = byte(v >> 8)
	*(*byte)(unsafe.Add(unsafe.Pointer(container), 7)) = byte(v)
}
