package cmdutil

import (
	"io"
	"os"

	"github.com/spf13/cobra"
)

// ReadInputFile returns the content of the file that the --file flag of cmd names, or of
// standard input when it is "-". Every command that takes a file reads it here.
func ReadInputFile(cmd *cobra.Command) ([]byte, error) {
	path, err := cmd.Flags().GetString("file")
	if err != nil {
		return nil, err
	}

	var data []byte
	switch path {
	case "": // such as from an unset variable
		return nil, InvalidInputf("--file is empty: give it the path of a file, or - for standard input")
	case "-":
		data, err = io.ReadAll(cmd.InOrStdin())
	default:
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, InvalidInputf("failed to read file: %w", err)
	}
	return data, nil
}
