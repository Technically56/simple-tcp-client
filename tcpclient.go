package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Kullanım: go run client.go <IP> <PORT> <ÖğrenciNumarası>")
		return
	}

	server_ip := os.Args[1]
	server_port := os.Args[2]
	student_id := os.Args[3]

	conn, error := net.Dial("tcp", server_ip+":"+server_port)
	if error != nil {
		fmt.Println("Bağlantı hatası")
		panic(error)
	}
	defer conn.Close()
	readBuffer := make([]byte, 1024)
	var requestCounter int
	for {
		conn.Write([]byte("merhaba\n"))
		requestCounter = requestCounter + 1
		n, _ := conn.Read(readBuffer)
		formattedData := strings.TrimSpace(string(readBuffer[:n]))
		fmt.Println("Request " + strconv.Itoa(requestCounter) + ":" + formattedData)
		if formattedData == "Derdin ne senin?" {
			break
		}
	}
	readBuffer = make([]byte, 1024)
	conn.Write([]byte(strings.TrimSpace(string(student_id))))
	n, _ := conn.Read(readBuffer)
	finalString := strings.TrimSpace(string(readBuffer[:n]))
	fmt.Println(finalString)
	if finalString == "Kaydedildi. Gorusuruz." {
		conn.Close()
		fmt.Println("Başarıyla kayıt edildi, son mesaj :" + finalString)
		return
	} else {
		conn.Close()
		panic("Son alınan yanıt doğru yanıtla eşleşmiyor!")
	}
}
