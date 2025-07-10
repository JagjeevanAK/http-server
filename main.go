package main

import (
	"fmt"
	"log"
	"os"
)

func main()  {
	stream, err := os.Open("message.txt")
	if err != nil {
		log.Fatal("Error: ",err)
	}

	for {
		data:= make([]byte, 8)
		n, err:= stream.Read(data)
		if err != nil{
			log.Fatal(err)
			break
		}
		fmt.Printf("read: %s\n", string(data[:n]))
	}
}