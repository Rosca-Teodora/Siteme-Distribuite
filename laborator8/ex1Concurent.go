// nu folosesc mutex, am gasit link-ul asta despre stateful goroutines care mi se pare ca se potriveste perfect pentru exercitiu
// https://gobyexample.com/stateful-goroutines

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	tip     string // "R" sau "W1", "W2", "W3", ...
	deScris int
	sursaId int // sursa initiala o sa o propag ca sa stiu la W4 cui sa trimit mesaj de tip W5
	writeId int // ca sa stie nodul principal ce acknowledge sa modifice
	replyCh chan Message
}

type Node struct {
	id       int
	x        int
	chIn     chan Message
	isBackup bool // false = nod activ, true = nod backup
}

type OngoingWrite struct {
	ack     int
	writeId int
	sursaId int
}

// o sa presupun ca toate nodurile se cunosc intre ele, deci au acces la lista de noduri
func (nod *Node) run(nodes []*Node) {
	writeIdPool := 0
	acksPerId := make(map[int]OngoingWrite)

	for {
		req := <-nod.chIn
		valCurenta := req.deScris
		switch req.tip {
		case "R":
			{
				//fmt.Printf("se citeste: %d\n", nod.x)
				req.replyCh <- Message{tip: "R2", deScris: nod.x}
			}
		case "W1": // scriere de la client
			{
				if nod.id == 0 { // daca e lider trimite direct mesajul tuturor nodurilor
					nod.x = valCurenta
					writeIdPool++
					acksPerId[writeIdPool] = OngoingWrite{ack: 0, writeId: writeIdPool, sursaId: req.sursaId} // super important pt ca atfel se efectueaza doar read-uri si imi da deadlock inainte sa afiseze confirmarile write-urilor (pt ca nu se mai trimit, ajung goroutine de client sa modifice ack-ul main care era initial pus doar per nod principal in loc de per write request)

					msg := Message{tip: "W3", deScris: valCurenta, sursaId: req.sursaId, writeId: writeIdPool, replyCh: req.replyCh}
					for i := 1; i < len(nodes); i++ {
						nodes[i].chIn <- msg
					}
				} else {
					if !nod.isBackup {
						nodes[0].chIn <- Message{tip: "W2", deScris: valCurenta, sursaId: nod.id, replyCh: req.replyCh} // forward catre nodul principal
					}
					// daca e backup nu face nimic, cum a ajuns un client la backup in primul rand...
				}
			}

		case "W2": // practic in punctul asta ar trebui sa ajunga oricum doar nodul lider dar pun un check oricum
			{
				if nod.id == 0 {
					nod.x = valCurenta
					writeIdPool++
					acksPerId[writeIdPool] = OngoingWrite{ack: 0, writeId: writeIdPool, sursaId: req.sursaId}

					msg := Message{tip: "W3", deScris: valCurenta, sursaId: req.sursaId, writeId: writeIdPool, replyCh: req.replyCh}
					for i := 1; i < len(nodes); i++ {
						nodes[i].chIn <- msg
					}
				}
			}
		case "W3":
			{
				nod.x = valCurenta

				ack := Message{tip: "W4", sursaId: req.sursaId, writeId: req.writeId, replyCh: req.replyCh}
				nodes[0].chIn <- ack
			}
		case "W4":
			{
				copy := acksPerId[req.writeId]
				copy.ack += 1
				acksPerId[req.writeId] = copy

				if acksPerId[req.writeId].ack == len(nodes)-1 {
					nodes[req.sursaId].chIn <- Message{tip: "W5", replyCh: req.replyCh}
				}
			}
		case "W5":
			{
				req.replyCh <- Message{tip: "W5"}
			}
		}
	}
}

// vreau sa simulez mai multi clienti care fac request-uri in acelasi timp
// initial luam fiecare request in parte si asteptam DIN MAIN sa se finalizeze ca sa trec la urmatorul
// ideea e ca desi rezolvam exercitiul mi se pare ca e o metoda destul de lazy si n-are sens intr-o situatie reala
// func client doar ia o instructiune si o cere intr-o gorutina a.i. sa se poata efectua concurent request-urile catre sistem
func client(line []string, nodes []*Node, clientId int, wg *sync.WaitGroup) {
	defer wg.Done()

	nodId := stringToInt(line[1])
	replyChClient := make(chan Message) // ca pe link-ul go by example, in loc sa raman cu un singur chOut per nod pun un canal de comunicare per request
	var msg Message
	if line[0] == "W" {
		msg = Message{tip: "W1", deScris: stringToInt(line[2]), sursaId: nodId, replyCh: replyChClient}
	} else {
		msg = Message{tip: "R", replyCh: replyChClient}
	}
	nodes[nodId].chIn <- msg

	raspuns := <-msg.replyCh // blocheaza clientul pana cand raspunde pe canalul de comunicare dintre el si nod

	fmt.Printf("client %d, a primit raspuns: %s\n", clientId, raspuns.tip)
	if raspuns.tip == "R2" {
		fmt.Printf("se citeste: %d\n", raspuns.deScris)
	}

}

func stringToInt(c string) int {
	cInt64, _ := strconv.ParseInt(c, 10, 0)
	return int(cInt64)
}

func main() {
	var wg sync.WaitGroup

	fisier, err := os.Open("input1.in")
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

	nodes := make([]*Node, 0)
	for i := 0; i < n; i++ {
		nodeC := Node{id: i, x: 0, chIn: make(chan Message, n+m)}
		nodes = append(nodes, &nodeC)
	}

	for i := 0; i < n; i++ {
		go nodes[i].run(nodes)
	}

	for i := 0; i < m; i++ {
		scanner.Scan()
		line := strings.Fields(scanner.Text())

		wg.Add(1)
		go client(line, nodes, i, &wg)
	}
	wg.Wait()
}
