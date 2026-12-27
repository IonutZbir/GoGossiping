# Go Gossiping

A distributed gossip-based information dissemination system
implemented in Go using gRPC.

This project was developed for the Distributed Systems and
Cloud Computing (SDCC) course at the University of Rome Tor Vergata.

## Project Overview

The goal of this project is to implement and evaluate different
gossip-based information dissemination strategies in a distributed
peer-to-peer system.

The system consists of N independent peer nodes connected through
a configurable network topology. Initially, only one node knows
a given word, which must eventually be disseminated to all the
other nodes.

At regular time intervals, each node randomly selects one of its
neighbors and interacts with it according to the configured
gossip strategy.

Three anti-entropy strategies are supported:

- **Push**: an informed node sends its information to a randomly
  selected neighbor.
- **Pull**: a node requests information from a randomly selected
  neighbor.
- **Push-Pull**: two nodes exchange their information within
  a single RPC.

The system assumes a failure-free environment.

## Architecture

Each peer runs as an independent process and acts as both a
gRPC client and a gRPC server.

The server handles incoming gossip requests, while the client
periodically initiates communication with randomly selected
neighbors.

The client and server share the local state of the node, which
is protected against concurrent access through synchronization
primitives.

The main features of the implementation are:

- Decentralized peer-to-peer communication.
- Configurable network topology.
- Support for Push, Pull and Push-Pull strategies.
- Concurrent gRPC client and server execution.
- Thread-safe shared node state.
- Lazy initialization and reuse of gRPC connections.
- Timeout management for remote procedure calls.
- Graceful shutdown through OS signals.
- Independent logging for each peer.
- Automated deployment of multiple peer processes.

## Dependencies

The following tools are required to build and run the project:

| Dependency | Description |
|------------|-------------|
| Go | Programming language and build toolchain |
| gRPC | Remote procedure call framework |
| Protocol Buffers | Message serialization and service definition |
| Bash | Execution of the deployment script |
| jq | Parsing the JSON configuration file |

Go dependencies are managed through Go modules and can be
downloaded using:

```bash
go mod download
```

### Installing jq

On Arch Linux:

```bash
sudo pacman -S jq
```

On Ubuntu or Debian:

```bash
sudo apt install jq
```

On Fedora:

```bash
sudo dnf install jq
```

On macOS:

```bash
brew install jq
```

The generated Protocol Buffers and gRPC source files are included
in the repository. Therefore, the Protocol Buffers compiler
(`protoc`) is only required when modifying the service definition
and regenerating the corresponding Go source files.

## Configuration

The system is configured through a JSON file, allowing different
experimental configurations without recompiling the application.

Example `config.json`:

```json
{
    "strategy": "push-pull",
    "interval_ms": 100,
    "initial_word": "hello",
    "initial_peer": 0,
    "peers": {
        "0": "localhost:50000",
        "1": "localhost:50001",
        "2": "localhost:50002"
    },
    "edges": [
        [0, 1],
        [0, 2],
        [1, 2]
    ]
}
```

### Configuration Parameters

| Parameter | Description |
|-----------|-------------|
| `strategy` | Gossip strategy: `push`, `pull` or `push-pull` |
| `interval_ms` | Time interval between gossip rounds, in milliseconds |
| `initial_word` | Information to be disseminated |
| `initial_peer` | Identifier of the initially informed node |
| `peers` | Mapping between peer identifiers and network addresses |
| `edges` | Undirected edges defining the network topology |

The number of nodes is determined automatically from the
`peers` field.

Each edge represents a bidirectional relationship between
two peers. The network topology must be connected to allow
information to reach every node.

## Running the Application

### Automatic Execution

The `run.sh` script automatically compiles the application,
reads the configuration file and launches an independent
process for each configured peer.

```bash
./run.sh config.json
```

If no configuration file is specified, the script uses
`config.json` by default.

To stop the application, press `Ctrl+C`.

The script sends a `SIGTERM` signal to all running peers,
allowing them to release their resources and shut down gracefully.

### Manual Execution

Alternatively, individual peers can be launched manually.

Build the application:

```bash
go build -o gossip .
```

Start each peer in a separate terminal:

```bash
./gossip --id 0 --config config.json
```

```bash
./gossip --id 1 --config config.json
```

```bash
./gossip --id 2 --config config.json
```

Each process must be assigned a unique peer identifier
defined in the configuration file.

### Command-Line Arguments

| Argument | Description | Default |
|----------|-------------|---------|
| `--id` | Identifier of the local peer | `0` |
| `--config` | Path to the JSON configuration file | None |

## Logging

When using the automatic deployment script, each peer writes
its output to a separate log file inside the `logs/` directory.

```text
logs/
├── node_0.log
├── node_1.log
└── node_2.log
```

To monitor a specific peer in real time:

```bash
tail -f logs/node_0.log
```

To monitor all peers simultaneously:

```bash
tail -f logs/node_*.log
```

Log files and compiled executables are excluded from
version control.

## Experimental Evaluation

The experimental evaluation aims to compare the performance
of the three gossip strategies under different configurations.

Experiments are conducted by varying:

- The number of peer nodes (e.g., 8, 16 and 32).
- The gossip strategy.

The main evaluation metrics are:

- **Convergence time**: the time required for all nodes
  to learn the initial word.
- **Convergence rounds**: the convergence time divided
  by the configured gossip interval.
- **RPC count**: the number of remote procedure calls
  performed until convergence.

The objective is to analyze the dissemination speed of
each strategy, with particular attention to the initial
and final phases of information propagation.
