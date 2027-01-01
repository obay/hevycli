package cmd

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/obay/hevycli/internal/output"
)

// commandTree is what --json-help prints: everything that --help says, of every command.
type commandTree struct {
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Description string        `json:"description"`
	Flags       []flagHelp    `json:"flags"` // --version is for hevycli alone, the others for every command
	Examples    []string      `json:"examples"`
	Commands    []commandHelp `json:"commands"`
}

type commandHelp struct {
	Command     string     `json:"command"`
	Usage       string     `json:"usage"`
	Summary     string     `json:"summary"`
	Description string     `json:"description"`
	Arguments   []string   `json:"arguments"`
	Flags       []flagHelp `json:"flags"`
	Examples    []string   `json:"examples"`
}

type flagHelp struct {
	Name        string `json:"name"`
	Shorthand   string `json:"shorthand,omitempty"`
	Type        string `json:"type"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description"`
}

// defineJSONHelpFlag adds --json-help to root. Root does nothing itself, so cobra calls
// its help function, before the configuration is loaded: like --help, it works without a
// key and with a config file that cannot be read.
func defineJSONHelpFlag(root *cobra.Command) {
	asJSON := root.Flags().Bool("json-help", false, "print the help of every command as JSON")
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd != root || !*asJSON {
			help(cmd, args)
			return
		}
		encoder := json.NewEncoder(output.Stdout)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(describe(root)) // only writing it can fail, and Execute reports that
	})
}

func describe(root *cobra.Command) commandTree {
	return commandTree{
		Name:        root.Name(),
		Version:     Version,
		Description: root.Long,
		Flags:       describeFlags(root.Flags()),
		Examples:    exampleLines(root),
		Commands:    describeCommands(root),
	}
}

// describeCommands returns the commands below parent that do something. Groups only hold
// others, and the removed commands are hidden.
func describeCommands(parent *cobra.Command) []commandHelp {
	var all []commandHelp
	for _, c := range parent.Commands() {
		switch {
		case c.Hidden || c.Name() == "help":
		case c.HasSubCommands():
			all = append(all, describeCommands(c)...)
		default:
			all = append(all, commandHelp{
				Command:     c.CommandPath(),
				Usage:       c.UseLine(),
				Summary:     c.Short,
				Description: c.Long,
				Arguments:   append([]string{}, regexp.MustCompile(`<[^>]+>`).FindAllString(c.Use, -1)...),
				Flags:       describeFlags(c.LocalNonPersistentFlags()),
				Examples:    exampleLines(c),
			})
		}
	}
	return all
}

func describeFlags(set *pflag.FlagSet) []flagHelp {
	flags := []flagHelp{}
	set.VisitAll(func(f *pflag.Flag) {
		if f.Name == "help" && f.Usage != "help for hevycli" {
			return // it is among the flags of hevycli
		}
		value := f.DefValue
		if value == "false" {
			value = ""
		}
		flags = append(flags, flagHelp{
			Name:        f.Name,
			Shorthand:   f.Shorthand,
			Type:        f.Value.Type(),
			Default:     value,
			Required:    f.Annotations[cobra.BashCompOneRequiredFlag] != nil,
			Description: f.Usage,
		})
	})
	return flags
}

func exampleLines(c *cobra.Command) []string {
	lines := []string{}
	for _, line := range strings.Split(c.Example, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
