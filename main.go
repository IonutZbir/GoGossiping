package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	cl "go-gossiping/src/client"
	cfg "go-gossiping/src/config"
	pb "go-gossiping/src/gossip"
	nd "go-gossiping/src/node"
	sv "go-gossiping/src/server"

	"google.golang.org/grpc"
)

var (
	id         = flag.Int("id", 0, "Id of the node")
	configPath = flag.String("config", "", "Path to config file")
)

func main() {
	flag.Parse()

	config, err := cfg.ParseConfig(*configPath)

	peerAddress, ok := config.Peers[*id]
	if !ok {
		log.Fatalf("No peer found with id: %d", *id)
	}

	lis, err := net.Listen("tcp", fmt.Sprintf("%s", peerAddress))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()

	/*
	 1. Create the node
	 2. Create the ServerGossip with node info
	 3. Create the ClietGossip with the node info
	*/

	node, err := nd.NewNode(peerAddress, *id, config)

	if err != nil {
		log.Fatalf("[Error] %v", err)
	}

	gossipClient := cl.NewGossipAppClient(node, config)
	gossipServer := sv.NewGossipServer(node)

	pb.RegisterGossipServer(grpcServer, gossipServer)

	gossipServer.GetServerInfo()

	// Start server in a separate goroutine
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	// Start client in the main goroutine
	gossipClient.Run()
}
