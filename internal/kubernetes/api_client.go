/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package kubernetes

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	vecuapi "github.com/aumovio/vecu-cli/internal/api"
	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/aumovio/vecu-cli/internal/filesystem"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
	"k8s.io/kubectl/pkg/cmd/util/podcmd"
)

func GenerateKubeConfig() error {
	kubeConfig := api.NewConfig()
	kubeConfigData, err := getKubeConfigData()
	if err != nil {
		return err
	}

	clusterName := kubeConfigData.ClusterName
	serverUrl := kubeConfigData.ClusterServerURL
	caCert, err := base64.StdEncoding.DecodeString(kubeConfigData.ClusterCACertificate)
	if err != nil {
		return err
	}
	namespace := kubeConfigData.Namespace

	// AddProject
	cluster := api.NewCluster()
	cluster.Server = serverUrl
	cluster.CertificateAuthorityData = caCert
	kubeConfig.Clusters[clusterName] = cluster

	authInfo := api.NewAuthInfo()
	authInfo.Exec = &api.ExecConfig{}
	authInfo.Exec.APIVersion = "client.authentication.k8s.io/v1beta1"
	authInfo.Exec.InteractiveMode = "Never"
	authInfo.Exec.Command = "vecu"
	authInfo.Exec.Args = append(authInfo.Exec.Args, "auth", "get-token")
	kubeConfig.AuthInfos[namespace] = authInfo

	context := api.NewContext()
	context.Cluster = clusterName
	context.Namespace = namespace
	context.AuthInfo = namespace
	kubeConfig.Contexts[namespace] = context

	kubeConfig.CurrentContext = namespace

	return config.CacheSaveKubeconfig("kubeconfig.yaml", *kubeConfig)
}

func isKubeConfigOutdated(kubeConfig *api.Config) bool {
	return (kubeConfig.CurrentContext == "") || (kubeConfig.AuthInfos[kubeConfig.CurrentContext].Exec == nil)
}

func EnsureKubeConfigPresent() error {
	kubeConfig, err := config.CacheLoadKubeconfig("kubeconfig.yaml")

	if (err != nil) || isKubeConfigOutdated(kubeConfig) {
		return GenerateKubeConfig()
	} else {
		return nil
	}
}

func getKubeConfigData() (*vecuapi.AccessTokenResponse, error) {
	serverUrl, err := config.GetCurrentProjectServerUrl()
	if err != nil {
		return nil, err
	}
	client, err := apiclient.New(serverUrl)
	if err != nil {
		return nil, err
	}
	return client.GetKubeClientConfig(context.TODO())
}

func GetKubeClientConfig() (clientcmd.OverridingClientConfig, error) {
	err := EnsureKubeConfigPresent()

	if err != nil {
		return nil, err
	}

	configBytes, err := os.ReadFile(filesystem.KubeConfigFilePath())
	if err != nil {
		return nil, err
	}

	clientCfg, err := clientcmd.NewClientConfigFromBytes(configBytes)
	if err != nil {
		return nil, err
	}

	return clientCfg, nil
	// fmt.Fprintln(os.Stderr, string(configBytes))

	// clientCfg, _ := clientcmd.NewClientConfigFromBytes(configBytes)
	// clientCfg.Namespace()
	// clientCfg.ClientConfig()

	// restConfig, err := clientcmd.RESTConfigFromKubeConfig(configBytes)
	// //restConfig, err := clientcmd.BuildConfigFromFlags("", filesystem.KubeConfigFilePath())

	// if err != nil {
	// 	return nil, err
	// }

	// return restConfig, nil
}

func GetKubeClient() (*kubernetes.Clientset, error) {

	clientConfig, err := GetKubeClientConfig()
	if err != nil {
		return nil, err
	}

	restConfig, err := clientConfig.ClientConfig()
	if err != nil {
		return nil, err
	}

	var kubeClient *kubernetes.Clientset

	kubeClient, err = kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, err
	}

	return kubeClient, nil
}

func GetPodList(ctx context.Context, selectorString string) (*corev1.PodList, error) {
	clientConfig, err := GetKubeClientConfig()
	if err != nil {
		return nil, err
	}
	clientset, err := GetKubeClient()
	if err != nil {
		return nil, err
	}
	namespace, _, err := clientConfig.Namespace()
	if err != nil {
		return nil, err
	}

	pods, err := clientset.
		CoreV1().
		Pods(namespace).
		List(ctx,
			metav1.ListOptions{
				LabelSelector: selectorString,
			})
	if err != nil {
		return nil, err
	}

	return pods, nil
}

func GetPod(ctx context.Context, vecuName string, vecuId string, partitionName string) (*corev1.Pod, error) {
	labelSet := labels.Set{
		"vecuId":        vecuId,
		"partitionName": partitionName,
	}

	labelSelector := labels.SelectorFromSet(labelSet).String()

	podList, err := GetPodList(ctx, labelSelector)

	if err != nil {
		return nil, err
	}

	if len(podList.Items) == 0 {
		return nil, fmt.Errorf("no pods found for vecu %v and partition %v", vecuName, partitionName)
	}

	if len(podList.Items) > 1 {
		return nil, fmt.Errorf("multiple pods found for vecu %v and partition %v", vecuName, partitionName)
	}

	return &podList.Items[0], nil
}

func getDefaultContainer(pod corev1.Pod) string {
	var defaultContainer string
	if len(pod.Spec.Containers) > 1 {
		if annotations := pod.GetAnnotations(); annotations != nil {
			if len(annotations[podcmd.DefaultContainerAnnotationName]) > 0 {
				defaultContainer = annotations[podcmd.DefaultContainerAnnotationName]
			}
		}

	}
	if defaultContainer == "" {
		return pod.Spec.Containers[0].Name
	}
	return defaultContainer
}
