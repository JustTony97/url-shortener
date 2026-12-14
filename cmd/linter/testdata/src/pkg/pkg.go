package main

import (
	"log"
	"os"
)

func bad() {
	panic("err")     // want `using panic is forbidden`
	log.Fatal("err") // want `calling log.Fatal outside main.main is forbidden`
	os.Exit(1)       // want `calling os.Exit outside main.main is forbidden`
}

func main() {
	if false {
		log.Fatal("ok")
		os.Exit(0)
		panic("err") // want `using panic is forbidden`
	}
}
