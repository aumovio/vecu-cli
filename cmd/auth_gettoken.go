/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"os"

	"k8s.io/apimachinery/pkg/runtime/serializer/json"
	"k8s.io/client-go/kubernetes/scheme"

	"github.com/aumovio/vecu-cli/internal/kubernetes"
	"github.com/spf13/cobra"
)

// getTokenCmd represents the getToken command
var getTokenCmd = &cobra.Command{
	Use:   "get-token",
	Short: "Retrieve a Kubernetes authentication token",
	Long: `Acts as an authentication plugin for Kubernetes.

Retrieves a token for use in kubeconfig, enabling secure access to Kubernetes clusters.

Example Kubernetes config:
...
users:
    - name: cx-vecu-dev
      user:
        exec:
          apiVersion: client.authentication.k8s.io/v1beta1
          interactiveMode: "Never"
          args:
          - "auth"
          - "get-token"
          command: vecu
...
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		tokenResponse, err := kubernetes.GetKubernetesToken()
		if err != nil {
			return err
		}

		serializer := json.NewSerializer(json.DefaultMetaFactory, scheme.Scheme, scheme.Scheme, true)
		return serializer.Encode(&tokenResponse, os.Stdout)

	},
}

func init() {
	authCmd.AddCommand(getTokenCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// getTokenCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// getTokenCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
