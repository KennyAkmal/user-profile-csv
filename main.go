package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

}

func signup() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Masukkan Nama Anda :")
	scanner.Scan()
}
