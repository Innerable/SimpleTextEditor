package input

import (
	"os"
	"syscall"
	"unsafe"
)

func TransferToRaw() syscall.Termios {
	//sets console to raw, beforehand saving the old config, and return it
	fd := int(os.Stdin.Fd())
	var old, raw syscall.Termios
	syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCGETS, uintptr(unsafe.Pointer(&old)))
	raw = old
	//set canon to 0 -> enter doesn't work , set echo to 0, output it console doesn't draw symbols etc
	raw.Lflag &^= (syscall.ICANON | syscall.ECHO | syscall.ISIG)
	syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCSETS, uintptr(unsafe.Pointer(&raw)))

	return old
}
func BackToNormal(old_cfg syscall.Termios, fd int) {
	syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCSETS, uintptr(unsafe.Pointer(&old_cfg)))
}
