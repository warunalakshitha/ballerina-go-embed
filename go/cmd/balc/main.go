// Command balc compiles a Ballerina package to BIR and writes it as a
// birpayload file for the application to embed.
//
//	go run ./cmd/balc -o program.bir ../bal
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	balcontext "github.com/ballerina-nutcracker/ballerina/context"
	"github.com/ballerina-nutcracker/ballerina/projects"
	"github.com/ballerina-nutcracker/ballerina/semtypes"

	"github.com/warunalakshitha/ballerina-go-embed/go/internal/birpayload"
)

func main() {
	out := flag.String("o", "program.bir", "output payload file")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: balc [-o file] <ballerina package dir>")
		os.Exit(2)
	}
	if err := compile(flag.Arg(0), *out); err != nil {
		fmt.Fprintln(os.Stderr, "balc:", err)
		os.Exit(1)
	}
}

func compile(pkgDir, out string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	buildOpts := projects.NewBuildOptionsBuilder().Build()
	result, err := projects.Load(os.DirFS(pkgDir), ".", projects.ProjectLoadConfig{
		BallerinaEnvFs:      os.DirFS(filepath.Join(home, projects.UserHomeDirName)),
		BuildOptions:        &buildOpts,
		CompilerEnvironment: balcontext.NewCompilerEnvironment(semtypes.CreateTypeEnv(), balcontext.TraceOff),
	})
	if err != nil {
		return err
	}
	if d := result.Diagnostics(); d.HasErrors() {
		return fmt.Errorf("loading %s: %v", pkgDir, d.Diagnostics())
	}
	project := result.Project()

	compilation := project.CurrentPackage().Compilation()
	if d := compilation.DiagnosticResult(); d.DiagnosticCount() > 0 {
		for _, diag := range d.Diagnostics() {
			fmt.Fprintln(os.Stderr, diag)
		}
		if d.HasErrors() {
			return fmt.Errorf("compilation failed")
		}
	}

	pkgs := projects.NewBallerinaBackend(compilation).BIRPackages()
	payload, err := birpayload.Encode(pkgs, project.Environment().TypeEnv())
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, payload, 0o644); err != nil {
		return err
	}
	fmt.Printf("balc: wrote %d BIR packages (%d bytes) to %s\n", len(pkgs), len(payload), out)
	return nil
}
