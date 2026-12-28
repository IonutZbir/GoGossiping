import argparse
import json
import random
import re
from typing import Any

Peers = dict[int, str]
Edges = list[list[int]]


class Config:
    def __init__(self) -> None:
        self._arguments: dict[str, dict[str, Any]] = {
            "n_peers": {
                "type": int,
                "required": True,
                "help": "Number of peers in the distributed system"
            },
            "strategy": {
                "type": str,
                "choices": ["push", " pull", " push-pull"],
                "default": "push-pull",
                "help": "Gossip dissemination strategy"
            },
            "interval_ms": {
                "type": int,
                "default": 100,
                "help": "Time interval between gossip rounds in milliseconds"
            },
            "initial_word": {
                "type": str,
                "default": "hello",
                "help": "Word to be disseminated"
            },
            "initial_peer": {
                "type": int,
                "default": 0,
                "help": "Identifier of the initially informed peer"
            },
            "topology": {
                "type": str,
                "choices": ["complete", " ring", " tree", " star", " random"],
                "default": "complete",
                "help": "Network topology"
            },
            "edge_probability": {
                "type": float,
                "default": 0.3,
                "help": "Probability of adding extra edges in a random topology"
            },
            "host": {
                "type": str,
                "default": "localhost",
                "help": "Hostname or IP address of the peers"
            },
            "base_port": {
                "type": int,
                "default": 50000,
                "help": "Starting port number for peer addresses"
            },
            "seed": {
                "type": int,
                "default": None,
                "help": "Random seed for reproducible topology generation"
            },
            "output": {
                "type": str,
                "default": "config.json",
                "help": "Output configuration file path"
            }
        }

        self._parser: argparse.ArgumentParser = argparse.ArgumentParser(
            description="Generate a configuration file for Go Gossiping",
            formatter_class=argparse.ArgumentDefaultsHelpFormatter
        )

        for name, options in self._arguments.items():
            self._parser.add_argument(
                f"--{name.replace('_', '-')}",
                dest=name,
                **options
            )

        self._args: argparse.Namespace = self._parser.parse_args()

    def get_args(self) -> argparse.Namespace:
        return self._args

    def _generate_peers(self) -> Peers:
        return {
            i: f"{self._args.host}:{self._args.base_port + i}"
            for i in range(self._args.n_peers)
        }

    def _generate_edges(self) -> Edges:
        topology: str = self._args.topology

        if topology == "complete":
            return self._complete()
        elif topology == "ring":
            return self._ring()
        elif topology == "tree":
            return self._tree()
        elif topology == "star":
            return self._star()
        elif topology == "random":
            return self._random()

        raise ValueError(f"Unknown topology: {topology}")

    def _complete(self) -> Edges:
        edges: Edges = []
        n: int = self._args.n_peers

        for i in range(n):
            for j in range(i + 1, n):
                edges.append([i, j])

        return edges

    def _ring(self) -> Edges:
        edges: Edges = []
        n: int = self._args.n_peers

        for i in range(n - 1):
            edges.append([i, i + 1])

        edges.append([n - 1, 0])

        return edges

    def _tree(self, k: int = 2) -> Edges:
        if k < 1:
            raise ValueError("k must be positive")

        return [
            [(i - 1) // k, i]
            for i in range(1, self._args.n_peers)
        ]


    def _star(self) -> Edges:
        n: int = self._args.n_peers
        rng = random.Random(self._args.seed)

        center: int = rng.randrange(n)

        return [
            [center, i]
            for i in range(n)
            if i != center
        ]

    def _random(self) -> Edges:
        # Start from a connected spanning tree and add
        # extra edges according to edge_probability.
        raise NotImplementedError("Random topology not implemented")

    def generate_config(self) -> None:
        config: dict[str, str | int | Peers | Edges] = {
            "strategy": self._args.strategy,
            "interval_ms": self._args.interval_ms,
            "initial_word": self._args.initial_word,
            "initial_peer": self._args.initial_peer,
            "peers": self._generate_peers(),
            "edges": self._generate_edges()
        }

        content: str = json.dumps(config, indent=4)

        # Format each edge on a single line.
        content = re.sub(
            r"\[\s*(\d+),\s*(\d+)\s*\]",
            r"[\1, \2]",
            content
        )

        with open(self._args.output, "w", encoding="utf-8") as f:
            f.write(content + "\n")

        print(f"Configuration generated: {self._args.output}")


if __name__ == "__main__":
    config = Config()
    config.generate_config()
