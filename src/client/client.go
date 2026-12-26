package client

import (
	"context"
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
	mu          sync.Mutex
	strategy    string
	intervalMs  int
	connections map[int]*PeerConnection
}

func NewGossipAppClient(nd *nd.Node, config *cfg.Config) *GossipAppClient {
	return &GossipAppClient{
		node:        nd,
		strategy:    config.Strategy,
		intervalMs:  config.IntervalMs,
		connections: make(map[int]*PeerConnection),
	}
}

func (g *GossipAppClient) Pull() error {
	receiverId, err := g.node.SelectRandomNeighbour()
	if err != nil {
		return fmt.Errorf("could not choose node to send rumor - %v\n", err)
	}

	receiverAddress, err := g.node.GetNeighbour(receiverId)
	if err != nil {
		return fmt.Errorf("could not get node to send rumor - %v\n", err)
	}

	conn, ok := g.connections[receiverId]
	if !ok {
		log.Printf("[INFO] no connection with node: %v -> %v, creating new connection...\n", receiverId, receiverAddress)
		conn, err = newPeerConnection(receiverAddress)
		if err != nil {
			return err
		}
		log.Printf("[INFO connection successful established with node: %v -> %v\n", receiverId, receiverAddress)
		g.connections[receiverId] = conn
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

func (g *GossipAppClient) Run() {
	ticker := time.NewTicker(
		time.Duration(g.intervalMs) * time.Millisecond,
	)
	defer ticker.Stop()

	log.Printf("[INFO] starting gossip with strategy %s and interval %d ms",
		g.strategy, g.intervalMs)

	for range ticker.C {
		var err error

		switch g.strategy {
		case "push":
			// err = g.Push()
			panic("not implemented")

		case "pull":
			err = g.Pull()

		case "push-pull":
			// err = g.PushPull()
			panic("not implemented")

		default:
			log.Printf("[ERROR] unknown strategy: %s", g.strategy)
			return
		}

		if err != nil {
			log.Printf("[ERROR] gossip round failed: %v", err)
		}
	}
}
