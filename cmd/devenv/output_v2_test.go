package devenv

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-core/cli"
)

func TestCLIOutputPolicy(t *testing.T) {
	root := NewRootCmd()
	cli.DeclareCobraBuiltins(root)
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	missing := &cobra.Command{Use: "unclassified-output", Hidden: true}
	root.AddCommand(missing)
	defer root.RemoveCommand(missing)
	if cli.ValidateOutputTree(root) == nil {
		t.Fatal("unclassified hidden command accepted")
	}
}

func TestDocumentConflictBeforeExecution(t *testing.T) {
	root := NewRootCmd()
	root.SilenceErrors = true
	root.SetArgs([]string{"status", "--json", "--summary", "--full"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "--summary") {
		t.Fatalf("conflicting selections: %v", err)
	}
}
