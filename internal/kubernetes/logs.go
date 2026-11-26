/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package kubernetes

import (
	"context"
	"fmt"
	"io"
	"os"

	corev1 "k8s.io/api/core/v1"
)

func GetPodLogs(ctx context.Context, pod corev1.Pod, follow bool) error {
	kubeClient, err := GetKubeClient()
	if err != nil {
		return fmt.Errorf("failed to get kube client: %v", err)
	}

	// Set the Follow option based on the input flag
	podLogOpts := corev1.PodLogOptions{
		Follow:    follow,
		Container: getDefaultContainer(pod),
	}

	req := kubeClient.CoreV1().Pods(pod.Namespace).GetLogs(pod.Name, &podLogOpts)

	podLogs, err := req.Stream(ctx)
	if err != nil {
		return fmt.Errorf("failed to open log stream: %v", err)
	}
	defer podLogs.Close()

	// Stream logs to stdout until interrupted
	// For non-follow mode, copy logs to a buffer
	_, err = io.Copy(os.Stdout, podLogs)
	if err != nil {
		return fmt.Errorf("failed to copy log stream: %v", err)
	}

	return nil
}
