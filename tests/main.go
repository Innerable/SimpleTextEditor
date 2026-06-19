package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"syscall"
	"unsafe"
)

type Termios struct {
	Iflag     uint32
	Oflag     uint32
	Cflag     uint32
	Lflag     uint32
	Line      uint8
	Cc        [32]uint8
	Pad_cgo_0 [3]byte
	Ispeed    uint32
	Ospeed    uint32
}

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

func main() {
	fmt.Print("\033[2J")
	file, err := os.Open("example.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var rows [][]rune // Змінили тип на слайс слайсів рун
	scanner := bufio.NewScanner(file)

	x := 1
	j := 0
	for scanner.Scan() {
		text := scanner.Text()
		rows = append(rows, []rune(text))

		fmt.Printf("\033[%d;1H", x)
		fmt.Printf(text)
		fmt.Printf(" the length is: %d", int(len(rows[j])))
		x++
		j++
	}
	fmt.Printf("\x1B[E")
	fmt.Printf("SINOK :   %d", int((len(rows[1]))-2))
	fmt.Printf("\x1B[E")
	//lets say i want to delete the 5 character from row 2 which is [1]
	desired_delete := 5
	for i := desired_delete - 1; i < int(len(rows[1]))-1; i++ {
		rows[1][i] = rows[1][i+1]
	}
	rows[1] = rows[1][0:int(len(rows[1])-1)]
	for _, value := range rows[1] {
		fmt.Printf(string(value))
	}
	fmt.Printf(" the length is: %d", int(len(rows[1])))

}
