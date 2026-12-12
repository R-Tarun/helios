package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/R-Tarun/helios/runner/internal/k8s"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListPodsArgs struct {
	Namespace     string `json:"namespace,omitempty" jsonschema:"Kubernetes namespace (empty for all namespaces)"`
	LabelSelector string `json:"label_selector,omitempty" jsonschema:"Optional label selector, e.g. app=checkout"`
}

type GetPodLogsArgs struct {
	Namespace string `json:"namespace" jsonschema:"Kubernetes namespace"`
	PodName   string `json:"pod_name" jsonschema:"Target pod name"`
	Container string `json:"container,omitempty" jsonschema:"Optional container name"`
	TailLines int64  `json:"tail_lines,omitempty" jsonschema:"Number of trailing log lines (default 100)"`
}

type GetEventsArgs struct {
	Namespace string `json:"namespace,omitempty" jsonschema:"Kubernetes namespace (empty for all namespaces)"`
}

type RestartDeploymentArgs struct {
	Namespace string `json:"namespace" jsonschema:"Kubernetes namespace"`
	Name      string `json:"name" jsonschema:"Deployment name to restart"`
	Approved  bool   `json:"approved" jsonschema:"Must be true after HITL approval"`
}

type ScaleDeploymentArgs struct {
	Namespace string `json:"namespace" jsonschema:"Kubernetes namespace"`
	Name      string `json:"name" jsonschema:"Deployment name to scale"`
	Replicas  int32  `json:"replicas" jsonschema:"Target replica count (0..50)"`
	Approved  bool   `json:"approved" jsonschema:"Must be true after HITL approval"`
}

func registerK8sTools(server *mcp.Server, client *k8s.Client) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_pods",
		Description: fmt.Sprintf("List pods and status/restart reasons in cluster %s", client.ClusterID),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args ListPodsArgs) (*mcp.CallToolResult, any, error) {
		pods, err := client.ListPods(ctx, args.Namespace, args.LabelSelector)
		if err != nil {
			return nil, nil, err
		}
		return jsonToolResult(map[string]any{
			"cluster_id": client.ClusterID,
			"pods":       pods,
		})
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_pod_logs",
		Description: fmt.Sprintf("Fetch recent container logs for a pod in cluster %s", client.ClusterID),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args GetPodLogsArgs) (*mcp.CallToolResult, any, error) {
		ns := args.Namespace
		if ns == "" {
			ns = "default"
		}
		logs, err := client.GetPodLogs(ctx, ns, args.PodName, args.Container, args.TailLines, 16000)
		if err != nil {
			return nil, nil, err
		}
		return jsonToolResult(map[string]any{
			"cluster_id": client.ClusterID,
			"namespace":  ns,
			"pod_name":   args.PodName,
			"logs":       logs,
		})
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_events",
		Description: fmt.Sprintf("List Kubernetes events in cluster %s", client.ClusterID),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args GetEventsArgs) (*mcp.CallToolResult, any, error) {
		events, err := client.GetEvents(ctx, args.Namespace)
		if err != nil {
			return nil, nil, err
		}
		return jsonToolResult(map[string]any{
			"cluster_id": client.ClusterID,
			"events":     events,
		})
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "restart_deployment",
		Description: fmt.Sprintf("HITL-gated: Rolling restart a deployment in cluster %s", client.ClusterID),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args RestartDeploymentArgs) (*mcp.CallToolResult, any, error) {
		if !args.Approved {
			return nil, nil, fmt.Errorf("restart_deployment requires approved=true from HITL")
		}
		msg, err := client.RestartDeployment(ctx, args.Namespace, args.Name)
		if err != nil {
			return nil, nil, err
		}
		return jsonToolResult(map[string]any{
			"cluster_id": client.ClusterID,
			"result":     msg,
		})
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "scale_deployment",
		Description: fmt.Sprintf("HITL-gated: Scale a deployment's replicas in cluster %s", client.ClusterID),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args ScaleDeploymentArgs) (*mcp.CallToolResult, any, error) {
		if !args.Approved {
			return nil, nil, fmt.Errorf("scale_deployment requires approved=true from HITL")
		}
		msg, err := client.ScaleDeployment(ctx, args.Namespace, args.Name, args.Replicas)
		if err != nil {
			return nil, nil, err
		}
		return jsonToolResult(map[string]any{
			"cluster_id": client.ClusterID,
			"result":     msg,
		})
	})
}

func jsonToolResult(payload any) (*mcp.CallToolResult, any, error) {
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(raw)},
		},
	}, nil, nil
}
