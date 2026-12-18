package cmd

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{
			name: "bare not found",
			err:  api.ErrNotFound,
			want: api.ExitNotFound,
		},
		{
			name: "wrapped rate limited",
			err:  fmt.Errorf("failed to fetch routines: %w", api.ErrRateLimited),
			want: api.ExitRateLimited,
		},
		{
			name: "wrapped network error",
			err:  fmt.Errorf("failed to fetch folders: %w", api.NewAPIError("NETWORK_ERROR", "connection refused")),
			want: api.ExitNetworkError,
		},
		{
			name: "wrapped decode error",
			err:  fmt.Errorf("failed to fetch folders: %w", api.NewAPIError("DECODE_ERROR", "bad body")),
			want: api.ExitGeneralError,
		},
		{
			name: "plain error",
			err:  errors.New("invalid folder ID"),
			want: api.ExitGeneralError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Errorf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}

func TestRejectUnknownSubcommands(t *testing.T) {
	newRoot := func() *cobra.Command {
		root := &cobra.Command{Use: "hevycli", SilenceUsage: true, SilenceErrors: true}
		group := &cobra.Command{Use: "workout"}
		group.AddCommand(&cobra.Command{Use: "list", RunE: func(*cobra.Command, []string) error { return nil }})
		root.AddCommand(group)
		rejectUnknownSubcommands(root)
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		return root
	}

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "known subcommand", args: []string{"workout", "list"}},
		{name: "bare group prints help", args: []string{"workout"}},
		{name: "unknown subcommand", args: []string{"workout", "delete", "abc"}, wantErr: `unknown command "delete" for "hevycli workout"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRoot()
			root.SetArgs(tt.args)
			err := root.Execute()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("Execute(%q) = %v, want nil", tt.args, err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErr {
				t.Errorf("Execute(%q) = %v, want %q", tt.args, err, tt.wantErr)
			}
		})
	}
}
