package server

import (
	"context"
	"fmt"
	"log"

	pb "go-gossiping/src/gossip"
	nd "go-gossiping/src/node"
)

type GossipServer struct {
	pb.UnimplementedGossipServer
	node *nd.Node
}

func NewGossipServer(nd *nd.Node) *GossipServer {
	return &GossipServer{
		node: nd,
	}
}

func (g *GossipServer) Push(ctx context.Context, rumor *pb.Rumor) (*pb.Ack, error) {
	// suppose we are node B
	// node A -> push node B
	// we receive the word, we must memorize who sent the word and update the node state
	log.Printf("[RPC] Push call from node %v\n", rumor.SenderId)

	g.node.SetWord(rumor.Word, int(rumor.SenderId))

	log.Printf("[RPC] Received and stored word=%s\n", rumor.Word)

	return &pb.Ack{}, nil

}

func (g *GossipServer) Pull(ctx context.Context, rumor *pb.PullRequest) (*pb.Rumor, error) {
	// suppose we are node B
	// node A -> pull node B
	// we receive pull request, node A asks for the word,
	log.Printf("[RPC] Pull call from node %v\n", rumor.SenderId)

	log.Printf("[RPC] Sending word=%s\n", g.node.GetWord())

	return &pb.Rumor{Word: g.node.GetWord(), SenderId: int32(g.node.Id)}, nil
}

func (g *GossipServer) PushPull(ctx context.Context, rumor *pb.Rumor) (*pb.Rumor, error) {
	// suppose we are node B
	// node A <-> push pull node B
	// we receive the word, we must memorize who sent the word, send back the word we know and then update the node state
	log.Printf("[RPC] Push-Pull call from node %v\n", rumor.SenderId)
	prev := g.node.GetWord()

	g.node.SetWord(rumor.Word, int(rumor.SenderId))

	log.Printf("[RPC] Received and stored word=%s\n", rumor.Word)
	log.Printf("[RPC] Sending word=%s\n", prev)

	return &pb.Rumor{Word: prev, SenderId: int32(g.node.Id)}, nil
}

func (g *GossipServer) GetServerInfo() {
	fmt.Printf("Server State: %s\n", g.node.String())
}
