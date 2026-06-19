package main

import (
	"SimpleTextEditor/input"
	"bufio"
	"fmt"
	"log"
	"os"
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

func main() {
	fd := int(os.Stdin.Fd())
	old_cfg := input.TransferToRaw()
	fmt.Print("\033[2J")
	file, err := os.OpenFile("example.txt", os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	var rows [][]rune // Змінили тип на слайс слайсів рун
	scanner := bufio.NewScanner(file)

	x := 1
	for scanner.Scan() {
		text := scanner.Text()
		rows = append(rows, []rune(text))

		fmt.Printf("\033[%d;1H", x)
		fmt.Printf(text)
		x++
	}
	file.Close()
	fmt.Printf("\033[0;0H")

	buf := make([]byte, 3)
	x = 1
	y := 1
	fmt.Print("\033[s")
	fmt.Printf("\033[40;1H")
	fmt.Printf("X:=%d, Y:=%d", x, y) //debug tool
	fmt.Printf("\033[K")
	fmt.Print("\033[u")
	for {
		os.Stdin.Read(buf)
		//CTRL+C
		if buf[0] == 3 {
			fmt.Print("\033[2J")
			fmt.Print("\033[1;1H")

			break
		} else if buf[0] == 10 {
			if y == len(rows[x-1])+1 {
				rows = append(rows[:x], append([][]rune{{}}, rows[x:]...)...) //reshifts every row
				y = 1
				x++
				fmt.Printf("\033[%d;%dH", x, y)
				fmt.Print("\033[1L")
			}
			/*fmt.Print("\033[s")

			fmt.Print("\033[u")*/

		} else if buf[0] == 127 || buf[0] == 8 { //BACKSPACE
			if y > 1 {
				y--
				fmt.Printf("\033[%d;%dH", x, y)
				fmt.Print("\033[s")
				fmt.Printf("\033[K")
				//changing the real var
				for i := y - 1; i < int(len(rows[x-1]))-1; i++ {
					rows[x-1][i] = rows[x-1][i+1]
				}
				rows[x-1] = rows[x-1][0:int(len(rows[x-1])-1)]

				//printing in console
				for i := y - 1; i < len(rows[x-1]); i++ {
					fmt.Printf(string(rows[x-1][i]))
				}
				fmt.Print("\033[u")
			} else {
				if x > 1 {
					oldLength := len(rows[x-2])
					rows[x-2] = append(rows[x-2], rows[x-1]...)
					y = oldLength + 1
					x--
					fmt.Printf("\033[%d;%dH", x, y)
					fmt.Printf("\033[%d;1H", x+1)
					fmt.Print("\033[1M")
					fmt.Printf("\033[%d;%dH", x, y)
					fmt.Printf(string(rows[x-1][oldLength:]))
					fmt.Printf("\033[%d;%dH", x, y)
					rows = append(rows[:x], rows[x+1:]...)
				}

			}
		} else if buf[0] == 27 && buf[1] == 91 && buf[2] == 65 { //arrow up
			if x != 1 {
				x--
				if y >= len(rows[x-1]) {
					y = len(rows[x-1]) + 1
				}
				fmt.Printf("\033[%d;%dH", x, y)
			}
		} else if buf[0] == 27 && buf[1] == 91 && buf[2] == 66 { //arrow down
			if x < len(rows) {
				x++
				if y > len(rows[x-1])+1 {
					y = len(rows[x-1]) + 1
				}
			}
			fmt.Printf("\033[%d;%dH", x, y)

		} else if buf[0] == 27 && buf[1] == 91 && buf[2] == 67 { //arrow right
			if x < len(rows) && y-1 == len(rows[x-1]) {
				y = len(rows[x]) + 1
				x++
				fmt.Printf("\033[%d;%dH", x, y)
			} else if x == len(rows) && y-1 == len(rows[x-1]) {
			} else {
				y++
				fmt.Printf("\033[%d;%dH", x, y)
			}

		} else if buf[0] == 27 && buf[1] == 91 && buf[2] == 68 { //arrow left
			if y != 1 {
				y--
				fmt.Printf("\033[%d;%dH", x, y)
			}

		} else {
			fmt.Printf("\033[4h")
			fmt.Printf(string(buf[0]))
			rows[x-1] = append(rows[x-1], '0')
			for i := int(len(rows[x-1])) - 1; i >= y; i-- {
				rows[x-1][i] = rows[x-1][i-1]
			}
			rows[x-1][y-1] = rune(buf[0])
			y++
		}

		fmt.Print("\033[s")
		fmt.Printf("\033[40;1H")
		fmt.Printf("X:=%d, Y:=%d, row_len %d", x, y, len(rows[x-1])) //debug tool
		fmt.Printf("\033[K")
		fmt.Print("\033[u")

	}
	writeFile, err := os.OpenFile("example.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer writeFile.Close()
	defer input.BackToNormal(old_cfg, fd)

	for _, row := range rows {
		_, err := writeFile.WriteString(string(row) + "\n")
		if err != nil {
			log.Fatal(err)
		}
	}

}
