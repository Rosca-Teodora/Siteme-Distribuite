// util: https://stackoverflow.com/questions/3398490/checking-if-a-channel-has-a-ready-to-read-value-using-go
package main

import "fmt"

type Operatie struct {
	pozitie   int
	tip       string // NOOP, INS, DEL, READ, SYNC
	idClient  int
	deAdaugat string // doar pt ins
}

type Client struct {
	id       int
	docLocal string
	buffer   []Operatie
	inputCh  chan Operatie
	serverCh *chan Operatie
}

type Server struct {
	document string
	clienti  []*Client // doar are sens ca server-ul sa stie de clienti, la fel cum un client stie de server-ul principal
	recvCh   chan Operatie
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
			}
		case "READ":
			{
				fmt.Printf("client %d: %s\n", client.id, client.docLocal)
			}
		case "SYNC":
			{
				for _, op := range client.buffer {
					*client.serverCh <- op
				}
				client.buffer = make([]Operatie, 0)
			}
		}
	}
}

func (server Server) run() {
	for {

		<-server.recvCh // sigur SYNC pt server

		// SYNC
		for i := 0; i < len(server.clienti); i++ {
			server.clienti[i].inputCh <- Operatie{tip: "SYNC"}

			// pt un client server-ul asculta canalul de receive intr-un mod non-blocking
			select {
			case opCurenta, ok := <-server.recvCh:
				if ok { // a primit operatie
					server.document = apply(opCurenta, server.document)
				}
			default: // buffer gol
				continue
			}

		}
	}
}

func IT(o1 Operatie, o2 Operatie) Operatie {
	if o1.tip == "ins" && o2.tip == "INS" {
		if o2.pozitie <= o1.pozitie {
			o1.pozitie += 1
		}
	}

	if o1.tip == "INS" && o2.tip == "DEL" {
		if o2.pozitie < o1.pozitie {
			o1.pozitie -= 1
		}
	}

	if o1.tip == "DEL" && o2.tip == "INS" {
		if o2.pozitie <= o1.pozitie {
			o1.pozitie += 1
		}
	}

	if o1.tip == "DEL" && o2.tip == "DEL" {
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
	case "DEL":
		{
			return s[:op.pozitie] + s[op.pozitie+1:]
		}
	case "INS":
		{
			return s[:op.pozitie] + op.deAdaugat + s[op.pozitie:]
		}
	}

	return s
}

func main() {
	// obs: canalul server-ului tb sa aiba un buffer de m (maximum de sync-uri pe care le poate primi ig?)
}
