/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package cobracompletion

import (
	"context"
	"strings"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

func GetVecuCompletionList(toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	vecuDisplayNames, err := c.GetListVecuDisplayNames(context.Background())

	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	completions := filterMatching(vecuDisplayNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetVecuConfigurationNamesCompletionList(toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	vecuConfigNames, err := c.GetVecuConfigurationNames(context.Background())

	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	completions := filterMatching(vecuConfigNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetVecuConfigurationVersionsCompletionList(configName string, toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	vecuConfigVersions, err := c.GetVecuConfigurationVersions(context.Background(), configName)

	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var versionNames []string
	for _, version := range vecuConfigVersions {
		versionNames = append(versionNames, version.Version)
	}

	completions := filterMatching(versionNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetPartitionCompletionList(vecuName string, toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	partitionNames, err := c.GetListPartitionNames(context.Background(), vecuName)

	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	completions := filterMatching(partitionNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetPartitionsForVecuConfigCompletionList(vecuConfigName string, vecuConfigVersion string, toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	if vecuConfigVersion == "" {
		vecuConfigVersion, err = c.GetLatestVersionForVecuConfig(context.Background(), vecuConfigName)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
	}

	configData, err := c.GetVecuConfigurationFileByConfigName(context.Background(), vecuConfigName, vecuConfigVersion)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var parsed struct {
		Partitions []struct {
			PartitionName string `yaml:"partitionName"`
		} `yaml:"partitions"`
	}

	err = yaml.Unmarshal(configData, &parsed)
	if err != nil {
		return nil, cobra.ShellCompDirectiveDefault
	}

	var partitionNames []string
	for _, p := range parsed.Partitions {
		partitionNames = append(partitionNames, p.PartitionName)
	}

	completions := filterMatching(partitionNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetVmCompletionList(toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	vmDisplayNames, err := c.GetListVmDisplayNames(context.Background())

	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	completions := filterMatching(vmDisplayNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetVmConfigurationNamesCompletionList(toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	vMConfigNames, err := c.GetVmConfigurationNames(context.Background())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	completions := filterMatching(vMConfigNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetVmConfigurationVersionsCompletionList(configName string, toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	vMConfigVersions, err := c.GetVmConfigurationVersions(context.Background(), configName)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var versionNames []string
	for _, version := range vMConfigVersions {
		versionNames = append(versionNames, version.Version)
	}

	completions := filterMatching(versionNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetSecretNamesCompletionList(toComplete string) ([]string, cobra.ShellCompDirective) {
	c, err := getApiClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	secretNames, err := c.GetSecretNames(context.Background())
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	completions := filterMatching(secretNames, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func GetProjectServerUrlsCompletionList(toComplete string) ([]string, cobra.ShellCompDirective) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var projectUrls []string
	for _, project := range cfg.Projects {
		projectUrls = append(projectUrls, project.ServerUrl)
	}

	completions := filterMatching(projectUrls, toComplete)

	return completions, cobra.ShellCompDirectiveDefault
}

func filterMatching(options []string, prefix string) []string {
	var matches []string
	for _, option := range options {
		if strings.HasPrefix(option, prefix) {
			matches = append(matches, option)
		}
	}
	return matches
}

func getApiClient() (*apiclient.ApiClient, error) {
	serverUrl, err := config.GetCurrentProjectServerUrl()
	if err != nil {
		return nil, err
	}
	c, err := apiclient.New(serverUrl)
	if err != nil {
		return nil, err
	}
	return c, nil
}
