# Helios (`helios-harness` & `helios-runner`)

Multi-cluster Kubernetes operations and incident response harness featuring a centralized Python agent loop with a **Human-in-the-Loop (HITL)** approval gate and per-cluster **Model Context Protocol (MCP)** runners over Streamable HTTP (`/mcp`).

---

## Architecture

```text
[Central Server: helios-harness (Python)]
- Agent loop + HITL gate
- MCP Client per cluster_id (e.g. cluster-a, cluster-b)
          │
          │  MCP over Streamable HTTP (/mcp)
    ┌─────┴────────────────────────┐
    ▼                              ▼
[helios-runner @ Cluster A]    [helios-runner @ Cluster B]
- Go MCP Server                • Go MCP Server
- client-go (In-Cluster SA)    • client-go (In-Cluster SA)

```

### Components

* **`helios-harness` (Python — Central Control Plane)**
* Runs the autonomous/assisted agent loop that interprets operational requests and plans Kubernetes actions.
* Enforces a **HITL gate** before executing mutating or high-risk actions (such as scaling deployments, deleting pods/resources, applying manifests, or draining nodes), requiring explicit human approval.
* Maintains an **MCP Client per `cluster_id**` (e.g., `cluster-a`, `cluster-b`) and communicates with remote runners over **MCP Streamable HTTP** (`/mcp`).


* **`helios-runner` (Go — Per-Cluster Execution Plane)**
* Deployed inside each target Kubernetes cluster.
* Exposes an **MCP Server** over Streamable HTTP at `/mcp`.
* Uses **`client-go`** with an **In-Cluster ServiceAccount (SA)** to execute cluster-scoped or namespace-scoped operations within its local cluster, avoiding direct external kubeconfig exposure to the central harness.



---

## Project Layout

```text
helios/
├── harness/                  # Python central server (agent loop, HITL gate, MCP clients)
│   ├── src/helios_harness/
│   │   ├── agent/            # Agent loop & tool routing
│   │   ├── hitl/             # Approval policies, queues & HITL gate
│   │   ├── mcp/              # Per-cluster Streamable HTTP MCP client manager
│   │   └── api/              # Control/approval endpoints & CLI/UI hooks
│   ├── pyproject.toml
│   └── .env.example
├── runner/                   # Go per-cluster MCP server
│   ├── cmd/runner/           # Entrypoint
│   ├── internal/
│   │   ├── k8s/              # client-go wrapper & RBAC-aware operations
│   │   └── mcpserver/        # Streamable HTTP (/mcp) server & tool definitions
│   ├── go.mod
│   └── go.sum
├── deploy/                   # Kubernetes manifests / Helm chart for helios-runner
│   ├── serviceaccount.yaml
│   ├── clusterrole.yaml
│   ├── clusterrolebinding.yaml
│   ├── deployment.yaml
│   └── service.yaml
└── README.md

```

---

## Prerequisites

* **Central Harness (`helios-harness`)**
* Python 3.11+
* LLM API credentials (configured for the agent loop)
* Network reachability to each `helios-runner` `/mcp` endpoint (via Ingress, Gateway, VPN, or service mesh)


* **Cluster Runners (`helios-runner`)**
* Go 1.22+ (for building from source)
* Access to target Kubernetes clusters (`cluster-a`, `cluster-b`, etc.)



---

## Quick Start

### 1. Deploy `helios-runner` to Target Clusters

Deploy `helios-runner` into each cluster with a dedicated ServiceAccount and least-privilege `ClusterRole` / `Role`:

```bash
# Target Cluster A
kubectl apply -f deploy/ --context cluster-a

# Target Cluster B
kubectl apply -f deploy/ --context cluster-b

```

Expose `/mcp` on each runner (for example via an internal Ingress, Service, or port-forward during local testing):

```bash
kubectl port-forward svc/helios-runner 8080:8080 --context cluster-a

```

### 2. Configure and Run `helios-harness`

```bash
cd harness
python -m venv .venv
source .venv/bin/activate
pip install -e .

cp .env.example .env
# Edit .env to register cluster_id -> Streamable HTTP /mcp URLs and auth tokens

```

Example cluster registry configuration:

```yaml
clusters:
  cluster-a:
    url: https://runner-a.internal.example.com/mcp
    auth_token: ${RUNNER_A_TOKEN}
  cluster-b:
    url: https://runner-b.internal.example.com/mcp
    auth_token: ${RUNNER_B_TOKEN}

```

Start the harness server:

```bash
helios-harness serve

```

---

## Human-in-the-Loop (HITL) Workflow

1. **Request & Plan:** A user or trigger submits a task (e.g., *"Check crashlooping pods in `payments` on `cluster-a` and restart the affected deployment"*).
2. **Read / Inspect:** Read-only MCP tools can run immediately or per policy to gather cluster state.
3. **HITL Gate Pause:** When the agent selects a write/destructive tool call, `helios-harness` pauses execution and records a pending approval request containing:
* Target `cluster_id`
* Tool name and arguments
* Risk classification / rationale


4. **Approve or Reject:** An operator reviews and approves or rejects the action.
5. **Execute & Resume:** On approval, the per-cluster MCP client invokes the tool over Streamable HTTP (`/mcp`) on `helios-runner`, which executes via `client-go` and returns the result to the agent loop.

---

## Security Considerations

* **Least-Privilege RBAC:** Scope each runner's In-Cluster ServiceAccount strictly to the verbs and resources required by its enabled MCP tools.
* **Transport & Auth:** Protect `/mcp` endpoints with TLS and strong authentication/authorization (e.g., mTLS, bearer tokens, or network policies), as MCP tools bridge agent reasoning to live cluster mutations.
* **Auditability:** Log every proposed tool call, HITL decision (approver, timestamp, outcome), and runner execution result.

---

## Development

### Run `helios-runner` Locally

```bash
cd runner
go test ./...
go run ./cmd/runner --listen :8080 --mcp-path /mcp

```

### Run `helios-harness` Tests

```bash
cd harness
pytest

```
