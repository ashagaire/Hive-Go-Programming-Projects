package main

import (
	"fmt"
	"numbersandbits/mybits"
)

func main() {
	input := uint32(1 << 31)
	fmt.Println(mybits.OneCount32(input))
}