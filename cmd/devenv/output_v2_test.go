package devenv

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-dev-env/pkg/status"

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

func TestPublicStatus(t *testing.T) {
	const private = "private-fixture-value"
	services := []status.ServiceStatus{{Name: "aws", Current: status.CurrentConfig{Account: private, Context: private}, Credentials: status.CredentialStatus{Warning: private}, HealthCheck: &status.HealthStatus{Message: private}, Details: map[string]string{"stderr": private}}}
	for _, options := range []cli.OutputOptions{{Format: "json"}, {Format: "json", Summary: true, Compact: true}, {Format: "yaml"}} {
		output, err := (publicStatus{options}).Format(services)
		if err != nil || strings.Contains(output, private) || !strings.Contains(output, "aws") {
			t.Fatalf("invalid public status: %v", err)
		}
	}
}
