package client

import (
	"context"
	"errors"
	"fmt"
	cfg "go-gossiping/src/config"
	pb "go-gossiping/src/gossip"
	nd "go-gossiping/src/node"
	"log"
	"time"

	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

/*
 * IDEA: una volta selezionato il nodo con cui comunicare (push, pull, push-pull), verifico se ho già una connessione stabilità. Se
 * la connessione esista già, la riutilizzo, altrimenti la creo.
 */

type PeerConnection struct {
	client pb.GossipClient
	conn   *grpc.ClientConn
}

func newPeerConnection(peerAddress string) (*PeerConnection, error) {
	conn, err := grpc.NewClient(peerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not establish connection with peer %v: %w\n", peerAddress, err)
	}

	client := pb.NewGossipClient(conn)

	return &PeerConnection{client: client, conn: conn}, nil
}

type GossipAppClient struct {
	node        *nd.Node
	strategy    string
	intervalMs  int
	connections map[int]*PeerConnection
	mu          sync.RWMutex
}

func NewGossipAppClient(nd *nd.Node, config *cfg.Config) *GossipAppClient {
	return &GossipAppClient{
		node:        nd,
		strategy:    config.Strategy,
		intervalMs:  config.IntervalMs,
		connections: make(map[int]*PeerConnection),
	}
}

func (g *GossipAppClient) Push() error {
	// Solo se il nodo è informato esegue push

	word := g.node.GetWord()

	if word == "" {
		return nil
	}

	receiverAddress, receiverId, err := g.getReceiver()
	if err != nil {
		return err
	}

	conn, err := g.getOrCreateConnection(receiverId, receiverAddress)

	if err != nil {
		return err
	}
	// rappresenta il contesto della singola chiamata RPC. Quando la chiamata termina, viene chiamata cancel() che cancella il contesto della chiamata RPC ma non
	// chiude il canale gRPC.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		500*time.Millisecond,
	)
	defer cancel()

	log.Printf("[INFO] sending push to node %v -> %v\n", receiverId, receiverAddress)

	response, err := conn.client.Push(ctx, &pb.Rumor{Word: word, SenderId: int32(g.node.Id)})
	if err != nil {
		return err
	}

	log.Printf("[INFO] received ack: from node %v\n", response.SenderId)

	return nil
}

func (g *GossipAppClient) Pull() error {
	receiverAddress, receiverId, err := g.getReceiver()
	if err != nil {
		return err
	}

	conn, err := g.getOrCreateConnection(receiverId, receiverAddress)

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		500*time.Millisecond,
	)
	defer cancel()

	log.Printf("[INFO] sending pull request to node %v -> %v\n", receiverId, receiverAddress)

	response, err := conn.client.Pull(ctx, &pb.PullRequest{SenderId: int32(g.node.Id)})
	if err != nil {
		return err
	}

	log.Printf("[INFO] received rumor: %v from node %v\n", response.Word, response.SenderId)

	g.node.SetWord(response.Word, int(response.SenderId))

	return nil
}

func (g *GossipAppClient) PushPull() error {
	receiverAddress, receiverId, err := g.getReceiver()
	if err != nil {
		return err
	}

	conn, err := g.getOrCreateConnection(receiverId, receiverAddress)

	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		500*time.Millisecond,
	)
	defer cancel()

	log.Printf("[INFO] sending push-pull to node %v -> %v\n", receiverId, receiverAddress)

	response, err := conn.client.PushPull(ctx, &pb.Rumor{Word: g.node.GetWord(), SenderId: int32(g.node.Id)})
	if err != nil {
		return err
	}

	log.Printf("[INFO] received rumor: %v from node %v\n", response.Word, response.SenderId)

	g.node.SetWord(response.Word, int(response.SenderId))

	return nil
}

func (g *GossipAppClient) getOrCreateConnection(receiverId int, receiverAddress string) (*PeerConnection, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	conn, ok := g.connections[receiverId]

	if ok {
		return conn, nil
	}

	conn, err := newPeerConnection(receiverAddress)
	if err != nil {
		return nil, err
	}

	g.connections[receiverId] = conn

	log.Printf("[INFO] gRPC channel created for node %d -> %s", receiverId, receiverAddress)

	return conn, nil
}

func (g *GossipAppClient) getReceiver() (string, int, error) {
	receiverId, err := g.node.SelectRandomNeighbour()
	if err != nil {
		return "", -1, fmt.Errorf("could not choose node to send rumor - %v\n", err)
	}

	receiverAddress, err := g.node.GetNeighbour(receiverId)
	if err != nil {
		return "", -1, fmt.Errorf("could not get node to send rumor - %v\n", err)
	}

	return receiverAddress, receiverId, nil
}

func (g *GossipAppClient) close() error {
	var err error

	for id, conn := range g.connections {
		err := conn.conn.Close()
		if err != nil {
			err = errors.Join(fmt.Errorf("could not close connection with peer %v: %w", id, err))
		}
	}
	return err
}

func (g *GossipAppClient) Run(ctx context.Context) error {
	ticker := time.NewTicker(
		time.Duration(g.intervalMs) * time.Millisecond,
	)
	defer ticker.Stop()

	log.Printf("[INFO] starting gossip with strategy %s and interval %d ms", g.strategy, g.intervalMs)

	var gossipRound func() error

	switch g.strategy {
	case "push":
		gossipRound = g.Push
	case "pull":
		gossipRound = g.Pull
	case "push-pull":
		gossipRound = g.PushPull
	default:
		log.Printf("[ERROR] unknown strategy: %s", g.strategy)
		return nil
	}

	// Al metodo Run passo il contesto dell' applicazione Client.
	// Tutte le connessione devono essere chiuse soltanto quando viene cancellato il context dell'interno Client.

	for {
		select {
		case <-ctx.Done():
			return g.close()

		case <-ticker.C:
			if err := gossipRound(); err != nil {
				log.Printf("[ERROR] gossip round failed: %v", err)
			}
		}
	}

}
