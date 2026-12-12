package k8s

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	ClusterID string
	Clientset *kubernetes.Clientset
}

func NewClient(clusterID, kubeConfigPath string) (*Client, error) { 
	cfg, err := buildConfig(kubeConfigPath)
	if err != nil {
		return nil, err
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}

	return &Client{
		ClusterID: clusterID,
		Clientset: cs,
	}, nil
}

func buildConfig(kubeConfigPath string) (*rest.Config, error) {
	if kubeConfigPath == "" {
		if cfg, err := rest.InClusterConfig(); err == nil {
			return cfg, nil
		}
		homeDir, err := os.UserHomeDir()
		if err == nil {
			defaultKubeConfigPath := filepath.Join(homeDir, ".kube", "config")
			if _, err := os.Stat(defaultKubeConfigPath); err == nil {
				kubeConfigPath = defaultKubeConfigPath
			}
		}
	}
	if kubeConfigPath == "" {
		return nil, fmt.Errorf("no in-cluster config or kubeconfig found")
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to build config from kubeconfig: %v", err)
	}
	return cfg, nil
}