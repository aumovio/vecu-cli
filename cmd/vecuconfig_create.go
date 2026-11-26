/*
Copyright 2026 AUMOVIO. All rights reserved.
*/
package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/aumovio/vecu-cli/internal/apiclient"
	"github.com/aumovio/vecu-cli/internal/config"
	"github.com/spf13/cobra"
)

// vecuconfigCreateCmd represents the vecuconfigCreate command
var vecuconfigCreateCmd = &cobra.Command{
	Use:   "create <configName> <configFile>",
	Short: "Create and upload a new vECU configuration",
	Long: `Creates and uploads a new vECU configuration or bumps up the version of a new vECU configuration
based on the configuration name and a provided configuration file.`,
	Example: `vecu vecuconfig create <configName> <configFile>
vecu vecuconfig get <configName> | vecu vecuconfig create <configName> -
cat <configFile> | vecu vecuconfig create <configName> -
echo <configFileContent> | vecu vecuconfig create <configName> -
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) != 2 {
			if err := cmd.Usage(); err != nil {
				return err
			}
			return fmt.Errorf("expected exactly two argument, got %d", len(args))
		}

		vecuConfigName := args[0]
		vecuConfigSource := args[1]

		var (
			input     *os.File
			inputName string
			err       error
		)

		if vecuConfigSource == "-" {
			input = os.Stdin
			inputName = "config.yaml"
		} else {
			_, err = os.Stat(vecuConfigSource)

			if err != nil {
				return err
			}

			input, err = os.Open(vecuConfigSource)

			if err != nil {
				return err
			}

			defer input.Close()
			inputName = filepath.Base(input.Name())
		}

		// Create a multipart/form-data File Upload similar as described in
		// https://gist.github.com/andrewmilson/19185aab2347f6ad29f5
		body := &bytes.Buffer{}
		writer := vecuconfigCreateNewMultipartWriter(body)
		part, _ := writer.CreateFormFile("file", inputName)
		_, err = vecuconfigCreateCopy(part, input)

		if err != nil {
			return err
		}

		err = writer.Close()

		if err != nil {
			return err
		}

		serverUrl, err := config.GetCurrentProjectServerUrl()
		if err != nil {
			return err
		}
		c, err := apiclient.New(serverUrl)
		if err != nil {
			return err
		}

		res, err := c.PostVecuConfigurationFile(context.Background(), vecuConfigName, writer.FormDataContentType(), body)

		if err != nil {
			return err
		}

		fmt.Println("\u2705 CREATE vECU configuration successful")
		fmt.Println(res)

		return nil
	},
}

type vecuconfigCreateMultipartWriter interface {
	CreateFormFile(fieldname, filename string) (io.Writer, error)
	Close() error
	FormDataContentType() string
}

var vecuconfigCreateNewMultipartWriter = func(body *bytes.Buffer) vecuconfigCreateMultipartWriter {
	return multipart.NewWriter(body)
}

var vecuconfigCreateCopy = io.Copy

func init() {
	vecuconfigCmd.AddCommand(vecuconfigCreateCmd)
}
