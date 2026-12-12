package k8s

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func (c *Client) RestartDeployment(ctx context.Context, namespace string, name string) (string, error) {
	if namespace == "" {
		namespace = "default"
	}

	if name == "" {
		return "", fmt.Errorf("deployment name is required")
	}

	patchPayload := map[string]any{
		"spec": map[string]any{
			"template": map[string]any{
				"metadata": map[string]any{
					"annotations": map[string]string{
						"kubectl.kubernetes.io/restartedAt": time.Now().Format(time.RFC3339),
					},
				},
			},
		},
	}

	rawPatch, err := json.Marshal(patchPayload)
	if err != nil {
		return "", err
	}

	updated, err := c.Clientset.AppsV1().Deployments(namespace).Patch(
		ctx,
		name,
		types.StrategicMergePatchType,
		rawPatch,
		metav1.PatchOptions{},
	)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("restarted deployment %s/%s (generation %d)", updated.Namespace, updated.Name, updated.Generation), nil
}

func (c *Client) ScaleDeployment(ctx context.Context, namespace, name string, replicas int32) (string, error) {
	if namespace == "" {
		namespace = "default"
	}

	if name == "" {
		return "", fmt.Errorf("deployment name is required")
	}

	if replicas < 0 || replicas > 50 {
		return "", fmt.Errorf("replicas out of allowed range [0..50]: %d", replicas)
	}

	patchPayload := map[string]any{
		"spec": map[string]any{
			"replicas": replicas,
		},
	}

	rawPatch, err := json.Marshal(patchPayload)
	if err != nil {
		return "", err
	}

	updated, err := c.Clientset.AppsV1().Deployments(namespace).Patch(
		ctx,
		name,
		types.StrategicMergePatchType,
		rawPatch,
		metav1.PatchOptions{},
	)

	if err != nil {
		return "", err
	}
	return fmt.Sprintf("scaled deployment %s/%s to %d replicas", updated.Namespace, updated.Name, replicas), nil
}
