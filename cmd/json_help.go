package cmd

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/obay/hevycli/internal/output"
)

// commandTree is what hevycli --json-help prints: everything that --help says, of every
// command. The shell of an agent can cut it after about 2,000 characters, so it starts with
// the commands that there are and how to get the help of one.
type commandTree struct {
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	More        string        `json:"more"`
	Index       []string      `json:"index"`
	Description string        `json:"description"`
	Flags       []flagHelp    `json:"flags"` // --version is for hevycli alone, the others for every command
	Examples    []string      `json:"examples"`
	Commands    []commandHelp `json:"commands"`
}

// groupHelp is the same for a group such as hevycli workout. A single command prints its
// own commandHelp.
type groupHelp struct {
	Command     string        `json:"command"`
	Summary     string        `json:"summary"`
	More        string        `json:"more"`
	Index       []string      `json:"index"`
	Description string        `json:"description"`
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

// jsonHelpValue is the value of --json-help of one command. It also sets --help: cobra then
// prints the help before it looks at the arguments or loads the configuration, so it works
// without a key and with a config file that cannot be read.
type jsonHelpValue struct {
	cmd *cobra.Command
	on  bool
}

func (f *jsonHelpValue) String() string   { return strconv.FormatBool(f.on) }
func (f *jsonHelpValue) Type() string     { return "bool" }
func (f *jsonHelpValue) IsBoolFlag() bool { return true }

func (f *jsonHelpValue) Set(value string) error {
	on, err := strconv.ParseBool(value)
	if err != nil {
		return err
	}
	f.on = on
	if on {
		return f.cmd.Flags().Set("help", "true")
	}
	return nil
}

// errJSONHelp is why --json-help printed nothing. A help function of cobra cannot return
// an error, so Execute takes it from here.
var errJSONHelp error

// defineJSONHelpFlags adds --json-help to root and every command below it. Like --help, it
// has to be defined on each: see defineHelpFlags.
func defineJSONHelpFlags(root *cobra.Command) {
	addJSONHelpFlag(root)
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if flag, ok := cmd.Flags().Lookup("json-help").Value.(*jsonHelpValue); !ok || !flag.on {
			help(cmd, args)
			return
		}
		var described any
		if described, errJSONHelp = describe(root, cmd); errJSONHelp != nil {
			return
		}
		encoder := json.NewEncoder(output.Stdout)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(described) // only writing it can fail, and Execute reports that
	})
}

func addJSONHelpFlag(c *cobra.Command) {
	usage := "print this help as JSON"
	if !c.HasParent() {
		usage = "print the help of every command as JSON"
	}
	c.Flags().Var(&jsonHelpValue{cmd: c}, "json-help", usage)
	c.Flags().Lookup("json-help").NoOptDefVal = "true"
	for _, sub := range c.Commands() {
		addJSONHelpFlag(sub)
	}
}

// describe returns what --json-help prints for cmd. A name that is not one of a command is
// an error, not the help of the group that it was looked for in.
func describe(root, cmd *cobra.Command) (any, error) {
	args := cmd.Flags().Args()
	if cmd.Name() == "help" {
		var err error
		if cmd, args, err = root.Find(args); err != nil {
			return nil, err
		}
	}
	commands := describeCommands(cmd)
	switch {
	case cmd.Hidden: // it was removed, and its check says what to do instead
		return nil, cmd.Args(cmd, args)
	case !cmd.HasSubCommands():
		return describeCommand(cmd), nil
	case len(args) > 0:
		return nil, cobra.NoArgs(cmd, args)
	}

	more := cmd.CommandPath() + " <command> --json-help prints the help of one command"
	index := make([]string, len(commands))
	for i, c := range commands {
		index[i] = strings.TrimPrefix(c.Command, cmd.CommandPath()+" ") + ": " + c.Summary
	}
	if cmd == root {
		return commandTree{
			Name:        root.Name(),
			Version:     Version,
			More:        more + " or group",
			Index:       index,
			Description: root.Long,
			Flags:       describeFlags(root, root.Flags()),
			Examples:    exampleLines(root),
			Commands:    commands,
		}, nil
	}
	return groupHelp{
		Command:     cmd.CommandPath(),
		Summary:     cmd.Short,
		More:        more,
		Index:       index,
		Description: cmd.Long,
		Commands:    commands,
	}, nil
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
			all = append(all, describeCommand(c))
		}
	}
	return all
}

func describeCommand(c *cobra.Command) commandHelp {
	return commandHelp{
		Command:     c.CommandPath(),
		Usage:       c.UseLine(),
		Summary:     c.Short,
		Description: c.Long,
		Arguments:   append([]string{}, regexp.MustCompile(`<[^>]+>`).FindAllString(c.Use, -1)...),
		Flags:       describeFlags(c, c.LocalNonPersistentFlags()),
		Examples:    exampleLines(c),
	}
}

func describeFlags(c *cobra.Command, set *pflag.FlagSet) []flagHelp {
	flags := []flagHelp{}
	set.VisitAll(func(f *pflag.Flag) {
		if c.HasParent() && (f.Name == "help" || f.Name == "json-help") {
			return // they are among the flags of hevycli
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
