package cmd

import (
	"errors"
	"fmt"
	"io"
)

func runVersion(args []string, stdout io.Writer) error {
	if len(args) > 0 {
		return errors.New("version 命令不接受参数")
	}
	_, err := fmt.Fprintf(stdout, "k8s-inspector %s\n", Version)
	return err
}
