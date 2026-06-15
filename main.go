package main

import (
	"fmt"
	"log"
	"strconv"

	"time"

	"github.com/ncruces/zenity"
	"github.com/tarm/serial"
	arduinocomm "github.com/z-sk1/arduino-comm"
)

var Device *arduinocomm.Device

func main() {
	portName, baud := ask()
	openPort(portName, baud)

	go readSerialLoop()
	setupTray()
}

func ask() (string, int) {
	port, err := zenity.Entry("Enter COM Port: (e.g COM3, COM5)")
	if err != nil {
		log.Fatal(err)
	}
	baud, err := zenity.Entry("Enter Baud: (e.g 9600, 112500)")
	if err != nil {
		log.Fatal(err)
	}

	intBaud, err := strconv.Atoi(baud)
	if err != nil {
		log.Fatal(err)
	}

	return port, intBaud
}

func openPort(comPort string, baud int) {
	c := &serial.Config{Name: comPort, Baud: baud}
	port, err := serial.OpenPort(c)
	if err != nil {
		log.Fatal(err)
	}

	Device = arduinocomm.New(port)
}

func readSerialLoop() {
	fmt.Println("Started reading serial...")
	buf := make([]byte, 128)
	var lineBuf []byte

	for {
		n, err := Device.Port.Read(buf)
		if err != nil {
			fmt.Println("Read error:", err)
			continue
		}

		if n > 0 {
			for _, b := range buf[:n] {
				if b == '\n' {
					fmt.Println(string(lineBuf))
					lineBuf = nil
				} else if b != '\r' {
					lineBuf = append(lineBuf, b)
				}
			}
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
}
