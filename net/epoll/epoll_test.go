package epoll

import (
	"testing"
)

func TestThatEpollCreateOk(t *testing.T) {
	epfd := MakeEpoll1(0)

	if epfd == INVALID_EPOLL {
		t.Errorf("expected fd, but got INVALID_EPOLL")
		return
	}

	epfd.Close()
}
