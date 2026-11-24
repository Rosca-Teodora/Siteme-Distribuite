// https://gobyexample.com/mutexes

package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
)

func gambleByzantine(nodes []Node, s int) {
	sCurent := 0

	for i := 0; i < len(nodes); i++ {
		randomBizantin := rand.IntN(100)
		if randomBizantin < 50 {
			sCurent += 1
			nodes[i].isByzantine = true

			if sCurent >= s {
				return
			}
		}
	}
}

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau Runda 2.
type Message struct {
	SenderID int
	Round    int
	Value    int // 0 sau 1
}

type Node struct {
	id          int
	x           int  // starea curenta x_i(t)
	isByzantine bool // comportamentul la iteratia curenta
}

// pentru adaugarea rezultatelor fiecarui nod (map[id nod][valoare finala])

type Container struct {
	mutex  sync.Mutex
	mapRez map[int]int
}

func (c *Container) Add(id int, nr int) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.mapRez[id] = nr
}

func (nod *Node) broadcastEveryone(valoare int, send []chan Message, t int) { // pt prima runda si king
	for i, ch := range send {
		ch <- Message{SenderID: nod.id, Round: t, Value: valoare}
		fmt.Printf("ch%d %d: Value: %d\n", nod.id, i, valoare)
	}
}

func (nod *Node) broadcastMalitiosState(valoare int, send []chan Message, t int) {
	for i, ch := range send {
		ch <- Message{SenderID: nod.id, Round: t, Value: (1 - valoare)}
		fmt.Printf("Malitios: ch%d %d: Value: %d\n", nod.id, i, valoare)
	}
}

func (nod *Node) broadcastMalitiosTie(send []chan Message, t int) {
	for i, ch := range send {
		valoareMalitioasa := rand.IntN(2)
		ch <- Message{SenderID: nod.id, Round: t, Value: valoareMalitioasa}
		fmt.Printf("Malitios: ch%d %d: Value: %d\n", nod.id, i, valoareMalitioasa)
	}
}

func returnMaj(frecv map[int]int) int {
	maj := 0
	if frecv[1] > frecv[0] {
		maj = 1
	}
	return maj
}

func (nod *Node) transformare(n int, recv []chan Message, send []chan Message, s int, t int, rezultate *Container, wg *sync.WaitGroup) {
	defer wg.Done()

	for true {
		// runda 1
		if !nod.isByzantine {
			nod.broadcastEveryone(nod.x, send, t)
		} else {
			nod.broadcastMalitiosState(nod.x, send, t)
		}

		frecv := make(map[int]int, 0)
		frecv[nod.x] = 1

		for _, ch := range recv {
			if ch == nil {
				continue
			}

			mesaj := <-ch
			_, ok := frecv[mesaj.Value]
			if ok {
				frecv[mesaj.Value] += 1
			} else {
				frecv[mesaj.Value] = 1
			}
		}

		maj := returnMaj(frecv)
		mult := frecv[maj]

		// runda 2
		var tie int
		if nod.id == t%n { // lider
			if nod.isByzantine {
				nod.broadcastMalitiosTie(send, t)
			} else {
				nod.broadcastEveryone(maj, send, t)
			}

			tie = maj
		} else { // non-lider
			ch := recv[t%n]
			mesajLider := <-ch
			tie = mesajLider.Value
		}

		if mult > n/2+s {
			nod.x = maj
		} else {
			nod.x = tie
		}

		if t > s+1 {
			rezultate.Add(nod.id, nod.x)
			return
		}

		t++
	}
}

func stringToInt(c string) int {
	cInt64, _ := strconv.ParseInt(c, 10, 0)
	return int(cInt64)
}

func startFlooding(n int, adj [][]int, nodes []Node, s int) map[int]int {
	var wg sync.WaitGroup
	t := 0 // runda 1 din lab e runda 0 aici
	rezultate := Container{mapRez: make(map[int]int)}

	// initializare matrice de canale
	canale := make([][]chan Message, n)
	for i := range n {
		canale[i] = make([]chan Message, n)
		for j := range n {
			canale[i][j] = make(chan Message, 3*n)
		}
	}

	for i := range n {
		var send []chan Message
		recv := make([]chan Message, n)

		for _, j := range adj[i] {
			send = append(send, canale[i][j])
		}

		for k := range n {
			for _, j := range adj[k] {
				if j == i && k != i {
					recv[k] = canale[k][i]
				}
			}
		}

		wg.Add(1)
		go nodes[i].transformare(n, recv, send, s, t, &rezultate, &wg)
	}

	wg.Wait()

	return rezultate.mapRez
}

func main() {
	var adj [][]int

	fisier, err := os.Open("input.in")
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

		nodes = append(nodes, Node{id: nodId, x: int(valoare)})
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

	gambleByzantine(nodes, s)

	mapRez := startFlooding(n, adj, nodes, s)
	fmt.Print("\n")
	for i := range n {
		if nodes[i].isByzantine {
			fmt.Printf("nodul %d a fost bizantin\n", nodes[i].id)
		}
		fmt.Printf("nodul %d a ajuns la rezultatul %d\n", nodes[i].id, mapRez[i])
	}

}
