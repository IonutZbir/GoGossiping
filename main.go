package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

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

	// Load configuration
	config, err := cfg.ParseConfig(*configPath)
	if err != nil {
		log.Fatalf("[ERROR] could not parse config: %v", err)
	}

	// Retrieve peer address
	peerAddress, ok := config.Peers[*id]
	if !ok {
		log.Fatalf("[ERROR] no peer found with id: %d", *id)
	}

	// Initialize node
	node, err := nd.NewNode(peerAddress, *id, config)
	if err != nil {
		log.Fatalf("[ERROR] could not initialize node: %v", err)
	}

	// Initialize TCP listener
	lis, err := net.Listen("tcp", peerAddress)
	if err != nil {
		log.Fatalf("[ERROR] failed to listen: %v", err)
	}

	// Initialize gRPC server and gossip components
	grpcServer := grpc.NewServer()

	gossipClient := cl.NewGossipAppClient(node, config)
	gossipServer := sv.NewGossipServer(node)

	pb.RegisterGossipServer(grpcServer, gossipServer)

	// Create application lifecycle context
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	// gossipServer.GetServerInfo()

	// Start server in a separate goroutine
	go func() {
		log.Printf("[INFO] gRPC server listening on %s", peerAddress)

		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("[ERROR] failed to serve: %v", err)
			cancel()
		}
	}()

	// Start client in the main goroutine
	if err := gossipClient.Run(ctx); err != nil {
		log.Printf("[ERROR] error in client: %v", err)
	}

	// Graceful shutdown
	log.Printf("[INFO] shutting down node %d...", *id)

	grpcServer.GracefulStop()

	log.Printf("[INFO] node %d stopped", *id)
}
