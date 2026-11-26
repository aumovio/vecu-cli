/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

/*
The following code is a derivative work of the code from the Kubernetes project
which is licensed under the Apache License, Version 2.0.
The reference implementation can be found at https://github.com/kubernetes/kubectl/blob/master/pkg/cmd/exec/exec.go
*/

/* Changes made:
- Added support for two execution modes (interactive vs non-interactive):
  * Non-interactive (default): Captures command output into buffers so it can be programmatically consumed
    (e.g., by CI systems like Jenkins). TTY is disabled, and Stdout/Stderr are set to bytes.Buffer.
  * Interactive: Attaches a TTY and streams I/O directly to the user's terminal for a developer-friendly experience.
    In this mode, Stdout goes to the terminal and Stderr is suppressed (consistent with typical TTY behavior).
*/

package kubernetes

import (
	"bytes"
	"context"
	"fmt"

	dockerterm "github.com/moby/term"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
	"k8s.io/kubectl/pkg/util/interrupt"
	"k8s.io/kubectl/pkg/util/term"
)

func SetupTTY() term.TTY {
	stdin, stdout, _ := dockerterm.StdStreams()
	t := term.TTY{
		Parent: &interrupt.Handler{},
		In:     stdin,
		Out:    stdout,
		Raw:    true,
	}
	return t
}

func Exec(ctx context.Context, pod corev1.Pod, command []string, interactive bool) (string, error) {
	kubeClient, err := GetKubeClient()
	if err != nil {
		return "", fmt.Errorf("failed to get kube client: %v", err)
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	var t term.TTY
	var sizeQueue remotecommand.TerminalSizeQueue
	var ttyEnabled bool

	if interactive {
		t = SetupTTY()
		sizeQueue = t.MonitorSize(t.GetSize())
		ttyEnabled = true
	}

	req := kubeClient.CoreV1().RESTClient().
		Post().
		Resource("pods").
		Name(pod.Name).
		Namespace(pod.Namespace).
		SubResource("exec")

	req.VersionedParams(&corev1.PodExecOptions{
		Command:   command,
		Stdin:     interactive,
		Stdout:    true,
		Stderr:    true,
		TTY:       ttyEnabled,
		Container: getDefaultContainer(pod),
	}, scheme.ParameterCodec)

	clientConfig, err := GetKubeClientConfig()
	if err != nil {
		return "", fmt.Errorf("failed to get kube client config: %v", err)
	}
	restConfig, err := clientConfig.ClientConfig()
	if err != nil {
		return "", fmt.Errorf("failed to get kube rest config: %v", err)
	}

	executor, err := remotecommand.NewSPDYExecutor(restConfig, "POST", req.URL())
	if err != nil {
		return "", fmt.Errorf("failed to initialize SPDY executor: %v", err)
	}

	streamOpts := remotecommand.StreamOptions{
		Stdin:             nil,
		Stdout:            &stdoutBuf,
		Stderr:            &stderrBuf,
		Tty:               ttyEnabled,
		TerminalSizeQueue: sizeQueue,
	}

	if interactive {
		streamOpts.Stdin = t.In
		streamOpts.Stdout = t.Out
		streamOpts.Stderr = nil
	}

	if interactive {
		err = t.Safe(func() error {
			return executor.StreamWithContext(ctx, streamOpts)
		})
	} else {
		err = executor.StreamWithContext(ctx, streamOpts)
	}

	if err != nil {
		return "", fmt.Errorf("failed to execute command: %v", err)
	}

	return stdoutBuf.String(), nil
}
