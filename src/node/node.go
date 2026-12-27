package node

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"

	cfg "go-gossiping/src/config"
)

type Node struct {
	PeerAddress     string
	Id              int
	word            string
	neighbours      map[int]string
	neighboursSlice []int
	mu              sync.RWMutex
	learnedFrom     int
}

func NewNode(peerAddress string, id int, config *cfg.Config) (*Node, error) {
	word := ""
	if id == config.InitialPeer {
		word = config.InitialWord
	}

	neighbours, err := computeGraph(id, config.Peers, config.Edges)
	if err != nil {
		return nil, fmt.Errorf("could not compute neighborhood: %v\n", err)
	}
	neighboursSlice := make([]int, 0, len(neighbours))
	for id := range neighbours {
		neighboursSlice = append(neighboursSlice, id)
	}

	return &Node{
		PeerAddress:     peerAddress,
		Id:              id,
		word:            word,
		neighbours:      neighbours,
		neighboursSlice: neighboursSlice,
	}, nil
}

func (nd *Node) GetWord() string {
	nd.mu.RLock()
	defer nd.mu.RUnlock()

	return nd.word
}

func (nd *Node) SetWord(word string, senderId int) {
	nd.mu.Lock()
	defer nd.mu.Unlock()

	if nd.word == "" && word != "" {
		nd.word = word
		nd.learnedFrom = senderId

		log.Printf("[LEARNED] node=%d word=%q from=%d", nd.Id, word, senderId)
	}
}

func (nd *Node) ExchangeWord(word string, senderId int) string {
	nd.mu.Lock()
	defer nd.mu.Unlock()
	prevWord := nd.word
	if nd.word == "" && word != "" {
		nd.word = word
		nd.learnedFrom = senderId

		log.Printf("[LEARNED] node=%d word=%q from=%d", nd.Id, word, senderId)
	}

	return prevWord
}

func (nd *Node) GetNeighbour(id int) (string, error) {
	neighAddress, ok := nd.neighbours[id]
	if !ok {
		return "", fmt.Errorf("no neighbour with id %v found\n", id)
	}
	return neighAddress, nil
}

func (nd *Node) SelectRandomNeighbour() (int, error) {

	if len(nd.neighboursSlice) == 0 {
		return -1, fmt.Errorf("no nieghbour to choose\n")
	}

	index := rand.Intn(len(nd.neighboursSlice))
	return nd.neighboursSlice[index], nil

}

func (nd *Node) String() string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "Node {\n")
	fmt.Fprintf(&sb, "  ID: %v\n", nd.Id)
	fmt.Fprintf(&sb, "  Address: %s\n", nd.PeerAddress)
	fmt.Fprintf(&sb, "  Word: %q\n", nd.GetWord())
	fmt.Fprintf(&sb, "  Neighbours: [\n")

	for id, peer := range nd.neighbours {
		fmt.Fprintf(&sb, "    %v: %s\n", id, peer)
	}

	fmt.Fprintf(&sb, "  ]\n")
	fmt.Fprintf(&sb, "}")

	return sb.String()
}

func computeGraph(id int, peers map[int]string, edges [][2]int) (map[int]string, error) {
	if _, exists := peers[id]; !exists {
		return nil, fmt.Errorf("peer %d does not exist", id)
	}

	neighbours := make(map[int]string)

	for _, edge := range edges {
		u, v := edge[0], edge[1]

		if u == v {
			return nil, fmt.Errorf("self-loop detected: %d", u)
		}

		addrU, existsU := peers[u]
		addrV, existsV := peers[v]

		if !existsU || !existsV {
			return nil, fmt.Errorf("invalid edge: (%d, %d)", u, v)
		}

		if u == id {
			neighbours[v] = addrV
		} else if v == id {
			neighbours[u] = addrU
		}
	}

	return neighbours, nil
}
