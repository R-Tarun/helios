package k8s

import (
	"context"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type PodSummary struct {
	Name      string   `json:"name"`
	Namespace string   `json:"namespace"`
	Phase     string   `json:"phase"`
	Ready     bool     `json:"ready"`
	Restarts  int32    `json:"restarts"`
	Reasons   []string `json:"reasons,omitempty"`
}

type EventSummary struct {
	Type     string `json:"type"`
	Reason   string `json:"reason"`
	Object   string `json:"object"`
	Message  string `json:"message"`
	Count    int32  `json:"count"`
	LastSeen string `json:"last_seen,omitempty"`
}

func (c *Client) ListPods(ctx context.Context, namespace string, labelSelector string) ([]PodSummary, error) {
	list, err := c.Clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, err
	}

	out := make([]PodSummary, 0, len(list.Items))

	for _, pod := range list.Items {
		ready := len(pod.Status.ContainerStatuses) > 0
		reasons := make([]string, 0)
		restarts := int32(0)
		for _, cs := range pod.Status.ContainerStatuses {
			restarts += cs.RestartCount
			if !cs.Ready {
				ready = false
				if cs.State.Waiting != nil && cs.State.Waiting.Reason != "" {
					reasons = append(reasons, cs.State.Waiting.Reason)
				} else if cs.State.Terminated != nil && cs.State.Terminated.Reason != "" {
					reasons = append(reasons, cs.State.Terminated.Reason)
				}
			}
		}

		out = append(out, PodSummary{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Phase:     string(pod.Status.Phase),
			Ready:     ready,
			Restarts:  restarts,
			Reasons:   reasons,
		})
	}

	return out, nil
}

func (c *Client) GetPodLogs(ctx context.Context, namespace, podName, container string, tailLines int64, maxBytes int) (string, error) {
	if tailLines <= 0 {
		tailLines = 100
	}

	if maxBytes <= 0 {
		maxBytes = 16000
	}

	opts := &corev1.PodLogOptions{
		TailLines: &tailLines,
	}

	if container != "" {
		opts.Container = container
	}

	req := c.Clientset.CoreV1().Pods(namespace).GetLogs(podName, opts)
	stream, err := req.Stream(ctx)

	if err != nil {
		return "", err
	}

	defer stream.Close()

	raw, err := io.ReadAll(io.LimitReader(stream, int64(maxBytes)))

	if err != nil {
		return "", err
	}

	text := string(raw)
	if len(raw) >= maxBytes {
		text += "\n\n...[truncated]..."
	}
	return text, nil
}

func (c *Client) GetEvents(ctx context.Context, namespace string) ([]EventSummary, error) {
	list, err := c.Clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	out := make([]EventSummary, 0, len(list.Items))

	for _, event := range list.Items {
		lastSeen := ""
		if !event.LastTimestamp.Time.IsZero() {
			lastSeen = event.LastTimestamp.Time.UTC().Format("2006-01-02T15:04:05Z")
		}
		out = append(out, EventSummary{
			Type:     event.Type,
			Reason:   event.Reason,
			Object:   fmt.Sprintf("%s/%s", event.InvolvedObject.Kind, event.InvolvedObject.Name),
			Message:  event.Message,
			Count:    event.Count,
			LastSeen: lastSeen,
		})
	}

	return out, nil
}
