package socket

import (
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestThatSocketCreateOk(t *testing.T) {
	socket := INVALID_SOCKET
	if err := MakeSocket(syscall.AF_INET, syscall.SOCK_STREAM, syscall.IPPROTO_TCP, &socket); err != syscall.F_OK {
		t.Errorf("socket: %d", socket)
		return
	}

	syscall.Close(socket.Int())
}

func TestThatSocketListenOk(t *testing.T) {
	socket := INVALID_SOCKET

	defer func() {
		if !socket.Invalid() {
			syscall.Close(socket.Int())
		}
	}()

	if err := MakeSocket(syscall.AF_INET, syscall.SOCK_STREAM, syscall.IPPROTO_TCP, &socket); err != syscall.F_OK {
		t.Errorf("socket: %d; err: %v\n", socket, err)
		return
	}

	if err := socket.SetOptInt(syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != syscall.F_OK {
		t.Errorf("%v\n", err)
		return
	}

	addr := AddrIn{}
	addr.PutFamily(syscall.AF_INET)
	addr.PutPort(28801)
	addr.PutAddr([4]byte{127, 0, 0, 1})

	if err := socket.Bind(&addr[0], addr.Len().Closer()); err != syscall.F_OK {
		t.Errorf("%v\n", err)
		return
	}

	if err := socket.Listen(65536); err != syscall.F_OK {
		t.Errorf("%v\n", err)
		return
	}

	wg := sync.WaitGroup{}
	wg.Go(func() {
		client := INVALID_SOCKET
		defer func() {
			if !client.Invalid() {
				syscall.Close(client.Int())
			}
		}()

		if err := MakeSocket(
			syscall.AF_INET,
			syscall.SOCK_STREAM|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC,
			0,
			&client); err != syscall.F_OK {
			return
		}

		client.SetOptInt(syscall.IPPROTO_TCP, syscall.TCP_NODELAY, 1)

		for range 1000 {
			if err := client.Connect(&addr[0], addr.Len().Closer()); err != syscall.F_OK {
				time.Sleep(time.Second)
				t.Logf("conn err: %v \n", err)
				continue
			}

			break
		}
	})

	conns := []Socket{}

	connAddr := AddrIn{}
	connAddrLen := uint32(0)

	buff := 0
	for range 100 {
		if errno := socket.Accept4(&connAddr[0], &connAddrLen, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, &buff); errno == syscall.F_OK {
			sock := Socket(buff)
			sock.SetOptInt(syscall.IPPROTO_TCP, syscall.TCP_NODELAY, 1)
			conns = append(conns, sock)
			t.Logf("conns: %v \n", conns)
			break
		}

	}

}
