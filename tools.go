package main

import (
	"encoding/hex"
	"fmt"
)

func printHex(b []byte) {
	fmt.Println(hex.Dump(b[:]))
}
