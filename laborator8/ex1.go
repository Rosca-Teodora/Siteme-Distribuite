// https://gobyexample.com/stateful-goroutines

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Message struct {
	tip     string // "R" sau "W1", "W2", "W3", ...
	deScris int
	sursaId int // sursa initiala o sa o propag ca sa stiu la W4 cui sa trimit mesaj de tip W5
}

type Node struct {
	id       int
	x        int
	chIn     chan Message
	chOut    chan Message
	isBackup bool // false = nod activ, true = nod backup
}

// o sa presupun ca toate nodurile se cunosc intre ele, deci au acces la lista de noduri
func (nod *Node) run(nodes []*Node) {
	acks := 0
	for {
		req := <-nod.chIn
		valCurenta := req.deScris
		switch req.tip {
		case "R":
			{
				fmt.Printf("se citeste: %d\n", nod.x)
				nod.chOut <- Message{tip: "R"}
			}
		case "W1": // scriere de la client
			{
				if nod.id == 0 { // daca e lider trimite direct mesajul tuturor nodurilor
					nod.x = valCurenta
					acks = 0
					msg := Message{tip: "W3", deScris: valCurenta, sursaId: req.sursaId}
					for i := 1; i < len(nodes); i++ {
						nodes[i].chIn <- msg
					}
				} else {
					if !nod.isBackup {
						nodes[0].chIn <- Message{tip: "W2", deScris: valCurenta, sursaId: nod.id} // forward catre nodul principal
					}
					// daca e backup nu face nimic, cum a ajuns un client la backup in primul rand...
				}
			}

		case "W2": // practic in punctul asta ar trebui sa ajunga oricum doar main-ul dar pun un check oricum
			{
				if nod.id == 0 {
					msg := Message{tip: "W3", deScris: valCurenta, sursaId: req.sursaId}
					for i := 1; i < len(nodes); i++ {
						nodes[i].chIn <- msg
					}
				}
			}
		case "W3":
			{
				nod.x = valCurenta

				ack := Message{tip: "W4", sursaId: req.sursaId}
				nodes[0].chIn <- ack
			}
		case "W4":
			{
				acks += 1
				if acks == len(nodes)-1 {
					nodes[req.sursaId].chIn <- Message{tip: "W5"}
				}
			}
		case "W5":
			{
				nod.chOut <- Message{tip: "W5"}
			}
		}
	}
}

func stringToInt(c string) int {
	cInt64, _ := strconv.ParseInt(c, 10, 0)
	return int(cInt64)
}

func main() {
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
		nodeC := Node{id: i, x: 0, chIn: make(chan Message, n+m), chOut: make(chan Message, n+m)}
		nodes = append(nodes, &nodeC)
	}

	for i := 0; i < n; i++ {
		go nodes[i].run(nodes)
	}

	for i := 0; i < m; i++ {
		scanner.Scan()
		line := strings.Fields(scanner.Text())
		fmt.Printf("Instructiunea %d:\n", i)

		nodId := stringToInt(line[1])
		var msg Message
		if line[0] == "W" {
			msg = Message{tip: "W1", deScris: stringToInt(line[2]), sursaId: nodId}
		} else {
			msg = Message{tip: "R"}
		}
		nodes[nodId].chIn <- msg

		raspuns := <-nodes[nodId].chOut
		fmt.Print("a primit raspuns: %s\n", raspuns.tip)
	}
}

// idee:
//
// go node.run() -> asculta pe canalul de intrare si in functie de ID si instructiuni trimite mesaje pe canalele de iesire
//
// pt nod principal: canal intrare cu buffer n + 1 (presupun ca se poate servi un singur client o data pt write si tb sa poata primi mesaje cat pentru toate nodurile )
// pt nod secundar: canal de intrare cu buffer
//
//
// nu sunt inchise niciodata canalele, loop de ascultare infinit ????
//
//
// intre client si nod se face un canal pentru a primi inapoi raspunsul ??
//
//
