// https://gobyexample.com/stateful-goroutines

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Message2 struct {
	tip         string // "R" sau "W1", "W2", "W3", ...
	deScris     int
	sursaId     int // sursa de data asta se refera la nodul de la care vine mesajul si pe canalele dintre noduri, NU doar la nodul care initiaza un write
	ongoingSync bool
	sursaSync   int
}

type Node2 struct {
	id              int
	x               int
	chIn            chan Message2
	chOut           chan Message2
	isMain          bool   // false = nod normal, true = replica principala
	principalCurent *Node2 // fiecare nod stie cine e principal in mom de fata ca sa poata face request catre el
}

// o sa presupun ca toate nodurile se cunosc intre ele, deci au acces la lista de noduri
func (nod *Node2) run(nodes []*Node2) {
	acks := 0
	for {
		req := <-nod.chIn
		valCurenta := req.deScris
		switch req.tip {
		case "R":
			{
				// fmt.Printf("se citeste: %d\n", nod.x)
				nod.chOut <- Message2{tip: "R", deScris: nod.x}
			}
		case "W1": // scriere de la client
			{
				if nod.isMain { // daca e lider mai intai da update la valoare, raspunde clientului
					nod.x = valCurenta
					nod.chOut <- Message2{tip: "W3"}
				} else {
					nod.principalCurent.chIn <- Message2{tip: "W2r", deScris: valCurenta, sursaId: nod.id}
				}
			}
		case "W2r":
			{ // pus din burta ca sa poata cere nodul curent statutul de principalitate
				if nod.isMain {
					nod.isMain = false
					nodes[req.sursaId].chIn <- Message2{tip: "W2", deScris: valCurenta}
					nod.principalCurent = nodes[req.sursaId]
				}
			}
		case "W2":
			{
				nod.isMain = true
				nod.principalCurent = nod

				nod.x = valCurenta

				msg := Message2{tip: "UPDATE", sursaId: nod.id}
				for i := 0; i < len(nodes); i++ {
					if nodes[i].id != nod.id {
						nodes[i].chIn <- msg
					}
				}

				nod.chOut <- Message2{tip: "W3"}
			}
		case "UPDATE": // caz intermediar pt ca aveam nevoie sa stiu mereu nodul principal si trebuie dupa ce acesta se schimba sa dau update chiar daca nu modific valoarea din nod
			{
				nod.principalCurent = nodes[req.sursaId]
			}
		case "W4":
			{
				nod.x = valCurenta
				nod.principalCurent = nodes[req.sursaId]

				ack := Message2{tip: "W5", sursaId: nod.id, sursaSync: req.sursaSync}
				if req.ongoingSync {
					ack.ongoingSync = true
				}

				nod.principalCurent.chIn <- ack
			}
		case "SYNC":
			{
				if !nod.isMain {
					nod.principalCurent.chIn <- Message2{tip: "SYNC", sursaId: req.sursaId}
				} else {
					acks = 0
					msg := Message2{tip: "W4", deScris: nod.x, ongoingSync: true, sursaId: nod.id, sursaSync: req.sursaId}
					for i := 0; i < len(nodes); i++ {
						if nodes[i].id != nod.id {
							nodes[i].chIn <- msg
						}
					}
				}
			}
		case "W5":
			{
				if req.ongoingSync {
					acks += 1
					if acks == len(nodes)-1 {
						nodes[req.sursaSync].chOut <- Message2{tip: "sync completed"}
					}
				}
			}
		}
	}
}

func stringToInt(c string) int {
	cInt64, _ := strconv.ParseInt(c, 10, 0)
	return int(cInt64)
}

func main() {
	fisier, err := os.Open("input2.in")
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

	nodes := make([]*Node2, 0)
	for i := 0; i < n; i++ {
		nodeC := Node2{id: i, x: 0, chIn: make(chan Message2, n+m), chOut: make(chan Message2, n+m)}
		nodes = append(nodes, &nodeC)
		nodes[i].principalCurent = nodes[0]
	}
	nodes[0].isMain = true

	for i := 0; i < n; i++ {
		go nodes[i].run(nodes)
	}

	for i := 0; i < m; i++ {
		scanner.Scan()
		line := strings.Fields(scanner.Text())
		//fmt.Printf("Instructiunea %d:\n", i)

		var msg Message2
		var raspuns Message2
		if line[0] == "SYNC" {
			msg = Message2{tip: "SYNC", sursaId: 0}
			nodes[0].chIn <- msg
			raspuns = <-nodes[0].chOut
		} else {

			nodId := stringToInt(line[1])

			switch line[0] {
			case "W":
				{
					msg = Message2{tip: "W1", deScris: stringToInt(line[2]), sursaId: nodId}
				}
			case "R":
				{
					msg = Message2{tip: "R"}
				}
			}

			nodes[nodId].chIn <- msg
			raspuns = <-nodes[nodId].chOut
		}

		if raspuns.tip == "R" {
			fmt.Println(raspuns.deScris)
		}
		//fmt.Printf("a primit raspuns: %s\n", raspuns.tip)
	}
}
