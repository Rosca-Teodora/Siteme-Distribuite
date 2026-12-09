// util: https://stackoverflow.com/questions/3398490/checking-if-a-channel-has-a-ready-to-read-value-using-go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Operatie struct {
	pozitie   int
	tip       string // NOOP, INS, DEL, READ, SYNC
	idClient  int
	deAdaugat string // doar pt ins
}

type Confirm struct {
	opDone string
	output string
}

type Client struct {
	id       int
	docLocal string
	buffer   []Operatie
	inputCh  chan Operatie
	serverCh *chan []Operatie
	outputCh chan Confirm
}

type Server struct {
	document string
	clienti  []*Client // doar are sens ca server-ul sa stie de clienti, la fel cum un client stie de server-ul principal
	recvCh   chan []Operatie
	outputCh chan Confirm
}

func (client Client) run() {
	client.buffer = make([]Operatie, 0)

	for {
		opReceived := <-client.inputCh

		switch opReceived.tip {
		case "INS", "DEL":
			{
				client.docLocal = apply(opReceived, client.docLocal)
				client.buffer = append(client.buffer, opReceived)
				client.outputCh <- Confirm{opDone: opReceived.tip}
			}
		case "READ":
			{
				client.outputCh <- Confirm{opDone: opReceived.tip, output: client.docLocal}
			}
		case "SYNC":
			{
				*client.serverCh <- client.buffer
				client.buffer = make([]Operatie, 0)
			}
		case "INS3", "DEL3":
			{
				s := opReceived
				newBuffer := make([]Operatie, 0)
				for _, l := range client.buffer {
					newBuffer = append(newBuffer, IT(l, opReceived))
					s = IT(opReceived, l)
				}
				client.buffer = newBuffer
				client.docLocal = apply(s, client.docLocal)

				//client.outputCh <- Confirm{opDone: opReceived.tip}
			}
		default: // noop sau READ3
			continue
		}
	}
}

func (server Server) run() {
	for {

		<-server.recvCh

		// SYNC
		for i := 0; i < len(server.clienti); i++ {
			server.clienti[i].inputCh <- Operatie{tip: "SYNC"}

			buffCurent := <-server.recvCh

			for _, opCurenta := range buffCurent {
				server.document = apply(opCurenta, server.document)

				opCurenta.tip += "3" // pasul trei adaugat la ins/ del ca sa stiu ca trebuie sincronizat
				for j := 0; j < len(server.clienti); j++ {
					if j != i {
						server.clienti[j].inputCh <- opCurenta
					}
				}
			}
		}
		server.outputCh <- Confirm{opDone: "SYNC"}
	}
}

func IT(o1 Operatie, o2 Operatie) Operatie {
	if (o1.tip == "INS" || o1.tip == "INS3") && (o2.tip == "INS" || o2.tip == "INS3") {
		if o2.pozitie < o1.pozitie || (o2.pozitie == o1.pozitie && o2.idClient < o1.idClient) {
			o1.pozitie += 1
		}
	}

	if (o1.tip == "INS" || o1.tip == "INS3") && (o2.tip == "DEL" || o2.tip == "DEL3") {
		if o2.pozitie < o1.pozitie {
			o1.pozitie -= 1
		}
	}

	if (o1.tip == "DEL" || o1.tip == "DEL3") && (o2.tip == "INS" || o2.tip == "INS3") {
		if o2.pozitie <= o1.pozitie {
			o1.pozitie += 1
		}
	}

	if (o1.tip == "DEL" || o1.tip == "DEL3") && (o2.tip == "DEL" || o2.tip == "DEL3") {
		if o2.pozitie < o1.pozitie {
			o1.pozitie -= 1
		} else if o2.pozitie == o1.pozitie {
			o1.tip = "noop"
		}
	}

	return o1
}

func apply(op Operatie, s string) string {
	switch op.tip {
	case "DEL", "DEL3":
		{
			return s[:op.pozitie] + s[op.pozitie+1:]
		}
	case "INS", "INS3":
		{
			return s[:op.pozitie] + op.deAdaugat + s[op.pozitie:]
		}
	}

	return s
}

func stringToInt(c string) int {
	cInt64, _ := strconv.ParseInt(c, 10, 0)
	return int(cInt64)
}

func main() {
	// obs: canalul server-ului tb sa aiba un buffer de m (maximum de sync-uri pe care le poate primi ig?)
	// sync-ul e tratat in main doar de server

	clienti := make([]*Client, 0)

	fisier, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Eroare la citire")
		return
	}
	defer fisier.Close()

	scanner := bufio.NewScanner(fisier)
	scanner.Scan()
	line := strings.Fields(scanner.Text())

	n := stringToInt(line[0])
	m := stringToInt(line[1])

	server := Server{document: "", recvCh: make(chan []Operatie), outputCh: make(chan Confirm)}

	for i := 0; i < n; i++ {
		client := Client{id: i, docLocal: "", inputCh: make(chan Operatie), serverCh: &server.recvCh, outputCh: make(chan Confirm)}
		clienti = append(clienti, &client)
	}

	server.clienti = clienti

	go server.run()

	for _, client := range clienti {
		go client.run()
	}

	for range m {
		scanner.Scan()
		line = strings.Fields(scanner.Text())

		if line[0] == "SYNC" {
			server.recvCh <- []Operatie{}
			<-server.outputCh
		} else {
			id := stringToInt(line[1])

			var op Operatie
			op.tip = line[0]
			op.idClient = id

			if line[0] == "DEL" || line[0] == "INS" {
				op.pozitie = stringToInt(line[2])
				if line[0] == "INS" {
					op.deAdaugat = line[3]
				}
			}

			clienti[id].inputCh <- op

			repl := <-clienti[id].outputCh
			if repl.opDone == "READ" {
				fmt.Printf("%s\n", repl.output)
			}
		}

	}
}
