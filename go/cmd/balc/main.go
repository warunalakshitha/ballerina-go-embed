// Command balc compiles a Ballerina package to a BIR payload file:
//
//	go run ./cmd/balc -o program.bir ../bal
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	balcontext "github.com/ballerina-nutcracker/ballerina/context"
	"github.com/ballerina-nutcracker/ballerina/projects"
	"github.com/ballerina-nutcracker/ballerina/semtypes"

	"github.com/warunalakshitha/ballerina-go-embed/go/internal/birpayload"
)

func main() {
	out := flag.String("o", "program.bir", "output file")
	flag.Parse()

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	opts := projects.NewBuildOptionsBuilder().Build()
	result, err := projects.Load(os.DirFS(flag.Arg(0)), ".", projects.ProjectLoadConfig{
		BallerinaEnvFs:      os.DirFS(filepath.Join(home, projects.UserHomeDirName)),
		BuildOptions:        &opts,
		CompilerEnvironment: balcontext.NewCompilerEnvironment(semtypes.CreateTypeEnv(), balcontext.TraceOff),
	})
	if err != nil {
		log.Fatal(err)
	}
	if d := result.Diagnostics(); d.HasErrors() {
		log.Fatal(d.Diagnostics())
	}
	project := result.Project()
	compilation := project.CurrentPackage().Compilation()
	if d := compilation.DiagnosticResult(); d.HasErrors() {
		log.Fatal(d.Diagnostics())
	}

	pkgs := projects.NewBallerinaBackend(compilation).BIRPackages()
	payload, err := birpayload.Encode(pkgs, project.Environment().TypeEnv())
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, payload, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("balc: wrote %d BIR packages to %s\n", len(pkgs), *out)
}
