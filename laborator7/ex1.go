package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

func gambleByzantine(nodes []Node, s int) {
	sCurent := 0

	for _, node := range nodes {
		randomBizantin := rand.IntN(100)
		if randomBizantin < 10 {
			sCurent += 1
			node.isByzantine = true

			if sCurent >= s {
				return
			}
		}
	}
}

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau Runda 2.
type Message struct {
	SenderID int
	Round    int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value    int // 0 sau 1
}

type Node struct {
	id          int // id-ul nodurilor trebuie sa inceapa de la 1 (id == t pt verificare lider)
	x           int // starea curenta x_i(t)
	s           int
	n           int  // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox       chan Message
}

func (nod *Node) broadcastEveryone(valoare int, send []chan Message, t int) { // pt prima runda si king
	for _, ch := range send {
		ch <- Message{SenderID: nod.id, Round: t, Value: valoare}
	}
}

// func (nod Node) recvFromKing(recv []chan Message, kingId int) { // pt nodurile non-king care

// }

func (nod *Node) broadcastMalitiosState(valoare int, send []chan Message, t int) {
	for _, ch := range send {
		ch <- Message{SenderID: nod.id, Round: t, Value: (1 - valoare)}
	}
}

func (nod *Node) broadcastMalitiosTie(send []chan Message, t int) {
	for _, ch := range send {
		valoareMalitioasa := rand.IntN(1)
		ch <- Message{SenderID: nod.id, Round: t, Value: valoareMalitioasa}
	}
}

func returnMaj(frecv map[int]int) int {
	maj := 0
	if frecv[1] > frecv[0] {
		maj = 1
	}
	return maj
}

func (nod *Node) transformare(n int, recv []chan Message, send []chan Message, s int, t int, wg *sync.WaitGroup) int {
	defer wg.Done()

	var maj int
	var mult int
	frecv := make(map[int]int, 0)

	for true {
		switch t {
		case 0: // runda 1
			{
				if nod.isByzantine {
					nod.broadcastEveryone(nod.x, send, t)
				} else {
					nod.broadcastMalitiosState(nod.x, send, t)
				}

				for _, ch := range recv {
					mesaj := <-ch
					_, ok := frecv[mesaj.Value]
					if ok {
						frecv[mesaj.Value] += 1
					} else {
						frecv[mesaj.Value] = 1
					}
				}

				maj := returnMaj(frecv)
				mult = frecv[maj]
			}
		default: // restul rundelor
			{
				if nod.id == t { // lider
					if nod.isByzantine {
						nod.broadcastMalitiosTie(send, t)
					} else {
						nod.broadcastEveryone(maj, send, t)
					}
				} else { // non-lider
					ch := recv[t]
					mesajLider := <-ch
					frecv[mesajLider.Value]++

					maj = returnMaj(frecv)
					mult = frecv[maj]

					if mult > n/2+s {
						nod.x = maj
					}
				}
			}
		}

		if t > s+1 {
			return nod.x
		}

		t++
	}
}

func stringToInt(c string) int {
	cInt64, _ := strconv.ParseInt(c, 10, 0)
	return int(cInt64)
}

func startFlooding(n int, adj [][]int, nodes []Node, s int) *Memory {
	var wg sync.WaitGroup
	var sCurent atomic.Int32
	memFin := NewMemory()
	maximRunde := (s + 1) * diametru(adj)

	// initializare matrice de canale
	canale := make([][]chan *Memory, n)
	for i := range n {
		canale[i] = make([]chan *Memory, n)
		for j := range n {
			canale[i][j] = make(chan *Memory, maximRunde+1)
		}
	}

	for i := range n {
		var send []chan *Memory
		var recv []chan *Memory

		for _, j := range adj[i] {
			send = append(send, canale[i][j])
		}

		for k := range n {
			for _, j := range adj[k] {
				if j == i {
					recv = append(recv, canale[k][j])
				}
			}
		}

		wg.Add(1)
		go nodes[i].transformare(recv, send, memFin, s, &sCurent, maximRunde, &wg)
	}

	wg.Wait()

	for i := range nodes {
		if !nodes[i].crashed {
			return nodes[i].M // initial luam o valoare dar nu o dadeam ca pointer deci nu se schimba si asa e mai usor sa iau pur si simplu elementele din memoria primului nod care nu a picat
		}
	}
	return NewMemory() // "missing return" real nu ar tb sa se intample pe date care verifica conditiile dar compiler
}

func main() {
	var adj [][]int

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
	s := stringToInt(line[1])

	scanner.Scan()
	line = strings.Fields(scanner.Text())
	nodes := make([]Node, 0, n)
	for i := range line {
		nodId := i
		valoare, _ := strconv.ParseInt(line[i], 10, 0)
		vecini := make([]int, 0)
		mem := NewMemory()
		mem.Add(Info{ID: nodId, Value: int(valoare)})

		nodes = append(nodes, Node{ID: nodId, Neighbors: vecini, M: mem, rounds: 0, crashed: false})
	}

	for i := 0; i < n; i++ {
		scanner.Scan()
		line = strings.Fields(scanner.Text())

		convertedLine := make([]int, 0)
		for j := range line {
			conv := stringToInt(line[j])
			convertedLine = append(convertedLine, conv)
		}
		adj = append(adj, convertedLine)
	}

	//fmt.Println(adj)
	fmt.Println(diametru(adj))

	memFin := startFlooding(n, adj, nodes, s)
	for _, i := range memFin.Sort() {
		fmt.Printf("(%d, %d)", i.ID, i.Value)
	}
	fmt.Print("\n")
	for i := range nodes {
		if nodes[i].crashed {
			fmt.Printf("nodul %d a dat crash\n", nodes[i].ID)
		}
	}

}
