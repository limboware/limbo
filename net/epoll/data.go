//go:build linux

package epoll

import (
	"unsafe"

	"github.com/limboware/limbo/enconding/binary"
)

// typedef union epoll_data {
// 		void *ptr;
// 		int fd;
// 		__uint32_t u32;
// 		__uint64_t u64;
// } epoll_data_t;

type Data byte

// void *ptr / int fd (4/8 byte)
func (x *Data) Value() uint {
	return binary.EndianInstance.Uint(x.Closer())
}

func (x *Data) Closer() *byte {
	return (*byte)(x)
}

func (x *Data) Pointer() unsafe.Pointer {
	return unsafe.Pointer(x)
}
