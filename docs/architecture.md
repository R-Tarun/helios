# System Architecture
```mermaid
sequenceDiagram
    autonumber
    participant Client as Client / UI / curl
    participant Harness as helios-harness (Python)
    participant DB as SQLite Store
    participant Runner as helios-runner (Go)
    participant K8s as Target K8s API

    Client->>Harness: POST /v1/sessions (prompt, cluster_id)
    Harness->>DB: Create session & initial state
    Harness->>Runner: Read tool call (pods / logs / events)
    Runner->>K8s: client-go read request
    K8s-->>Runner: Resource data
    Runner-->>Harness: Trimmed JSON response

    alt Agent proposes remediation (e.g. restart_deployment)
        Harness->>DB: Save pending HITL approval
        Harness-->>Client: Session status = waiting_approval + approval details
        Client->>Harness: POST /v1/approvals/{id}/resolve (approve / reject)
        Harness->>DB: Mark approval approved / rejected
        alt Approved
            Harness->>Runner: Write tool call (restart_deployment)
            Runner->>K8s: client-go mutation
            K8s-->>Runner: Updated state
            Runner-->>Harness: Mutation result
        else Rejected
            Harness->>DB: Record rejection & resume loop
        end
    end

    Harness-->>Client: Final diagnosis / action summary

```

# Incident + HITL Sequence
```mermaid
sequenceDiagram
    autonumber
    participant Client as Client / UI / curl
    participant Harness as helios-harness (Python)
    participant DB as SQLite Store
    participant Runner as helios-runner (Go)
    participant K8s as Target K8s API

    Client->>Harness: POST /v1/sessions (prompt, cluster_id)
    Harness->>DB: Create session & initial state
    Harness->>Runner: Read tool call (pods / logs / events)
    Runner->>K8s: client-go read request
    K8s-->>Runner: Resource data
    Runner-->>Harness: Trimmed JSON response

    alt Agent proposes remediation (e.g. restart_deployment)
        Harness->>DB: Save pending HITL approval
        Harness-->>Client: Session status = waiting_approval + approval details
        Client->>Harness: POST /v1/approvals/{id}/resolve (approve / reject)
        Harness->>DB: Mark approval approved / rejected
        alt Approved
            Harness->>Runner: Write tool call (restart_deployment)
            Runner->>K8s: client-go mutation
            K8s-->>Runner: Updated state
            Runner-->>Harness: Mutation result
        else Rejected
            Harness->>DB: Record rejection & resume loop
        end
    end

    Harness-->>Client: Final diagnosis / action summary
```