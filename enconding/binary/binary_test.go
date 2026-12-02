package binary

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

func TestThatEndianNOk(t *testing.T) {
	value := uint(1231232131)

	if res := EndianInstance.Uint((*byte)(unsafe.Pointer(&value))); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatEndian8Ok(t *testing.T) {
	value := (&[1]byte{0xA})[0]

	if res := EndianInstance.Uint8(&value); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatEndian16Ok(t *testing.T) {
	value := uint16(16)

	if res := EndianInstance.Uint16((*byte)(unsafe.Pointer(&value))); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatEndian32Ok(t *testing.T) {
	value := uint32(421)

	if res := EndianInstance.Uint32((*byte)(unsafe.Pointer(&value))); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatEndian64Ok(t *testing.T) {
	value := uint64(123213421)

	if res := EndianInstance.Uint64((*byte)(unsafe.Pointer(&value))); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatLittleEndianNOk(t *testing.T) {
	const size = 8

	value := make([]byte, size)
	binary.LittleEndian.PutUint64(value, uint64(2137263871638681))

	expected := uint(binary.LittleEndian.Uint64(value))

	if res := LittleEndianInstance.Uint(&value[0], size); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}

func TestThatLittleEndian8Ok(t *testing.T) {
	value := (&[1]byte{0xA})[0]

	if res := LittleEndianInstance.Uint8(&value); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatLittleEndian16Ok(t *testing.T) {
	value := [2]byte{0x0, 0xA}
	expected := binary.LittleEndian.Uint16(value[:])

	if res := LittleEndianInstance.Uint16(&value[0]); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}

func TestThatLittleEndian32Ok(t *testing.T) {
	value := [4]byte{0x0, 0x0, 0xF, 0xF}
	expected := binary.LittleEndian.Uint32(value[:])

	if res := LittleEndianInstance.Uint32(&value[0]); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}

func TestThatLittleEndian64Ok(t *testing.T) {
	value := [8]byte{0x0, 0x0, 0xA, 0xB, 0xA, 0x1, 0x4, 0x1}
	expected := binary.LittleEndian.Uint64(value[:])

	if res := LittleEndianInstance.Uint64(&value[0]); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}

func TestThatBigEndian8Ok(t *testing.T) {
	value := (&[1]byte{0xA})[0]

	if res := BigEndianInstance.Uint8(&value); res != value {
		t.Errorf("expected %d, but got %d", value, res)
	}
}

func TestThatBigEndian16Ok(t *testing.T) {
	value := [2]byte{0x0, 0xA}
	expected := binary.BigEndian.Uint16(value[:])

	if res := BigEndianInstance.Uint16(&value[0]); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}

func TestThatBigEndian32Ok(t *testing.T) {
	value := [4]byte{0x0, 0x0, 0xA, 0xB}
	expected := binary.BigEndian.Uint32(value[:])

	if res := BigEndianInstance.Uint32(&value[0]); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}

func TestThatBigEndian64Ok(t *testing.T) {
	value := [8]byte{0x0, 0x0, 0xA, 0xB, 0xA, 0x1, 0x4, 0x1}
	expected := binary.BigEndian.Uint64(value[:])

	if res := BigEndianInstance.Uint64(&value[0]); res != expected {
		t.Errorf("expected %d, but got %d", expected, res)
	}
}
