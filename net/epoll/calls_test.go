package epoll

import (
	"syscall"
	"testing"
)

func TestThatEpollCreate1Ok(t *testing.T) {
	fd := 0

	if errno := Create1(0, &fd); errno != syscall.F_OK {
		t.Errorf("expected ok, but got %d", errno)
		return
	}

	Close(fd)
}