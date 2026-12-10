package cmdutil

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigPath(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "flag set", args: []string{"child", "--config", "/tmp/other.yaml"}, want: "/tmp/other.yaml"},
		{name: "flag unset", args: []string{"child"}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			root := &cobra.Command{Use: "root"}
			root.PersistentFlags().String("config", "", "config file")
			root.AddCommand(&cobra.Command{Use: "child", Run: func(cmd *cobra.Command, _ []string) {
				got = ConfigPath(cmd)
			}})
			root.SetArgs(tt.args)
			require.NoError(t, root.Execute())
			assert.Equal(t, tt.want, got)
		})
	}
}
