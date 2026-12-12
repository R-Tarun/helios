package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/R-Tarun/helios/runner/internal/k8s"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	defaultCluster := os.Getenv("CLUSTER_ID")
	if defaultCluster == "" {
		defaultCluster = "unknown-cluster"
	}
	defaultAddr := os.Getenv("LISTEN_ADDR")
	if defaultAddr == "" {
		defaultAddr = ":8080"
	}

	clusterID := flag.String("cluster-id", defaultCluster, "Cluster identifier")
	addr := flag.String("addr", defaultAddr, "Http listen address")
	kubeconfig := flag.String("kubeconfig", os.Getenv("KUBECONFIG"), "Path to kubeconfig file (optional, defaults to in-cluster config)")

	flag.Parse()

	client, err := k8s.NewClient(*clusterID, *kubeconfig)
	if err != nil {
		log.Fatalf("failed to initialize k8s client: %v", err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "helios-runner",
		Version: "0.1.0",
	}, nil)
	registerK8sTools(server, client)

	mcpHandler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return server
	}, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.Handle("/mcp", mcpHandler)

	log.Printf("helios MCP runner starting for cluster=%s on %s/mcp", client.ClusterID, *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
