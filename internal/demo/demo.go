package demo

import (
	"context"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
)

// Option changes how RunShellScript runs a script.
type Option func(*options)

type options struct {
	rewrites []func(script string) string
}

// batCmd is appended to kubectl commands that print yaml
const batCmd = "bat --language=yaml --color=always --style=plain --paging=never"

var yamlOutput = regexp.MustCompile(`^\s*kubectl\s.*(?:-o|--output)[ =]?yaml\b`)

// RunWithBatRewrite pipes every "kubectl ... -o yaml" line of the script through bat for syntax highlighting.
// It does nothing when bat is not installed.
//
// Only simple one-line commands are rewritten. Lines that already use pipes, redirects, command substitution,
// comments, line continuations or other commands on the same line are left alone.
func RunWithBatRewrite() Option {
	return func(o *options) {
		_, err := exec.LookPath("bat")
		if err != nil {
			return
		}

		o.rewrites = append(o.rewrites, rewriteYamlWithBat)
	}
}

func rewriteYamlWithBat(script string) string {
	lines := strings.Split(script, "\n")

	for i, line := range lines {
		if !yamlOutput.MatchString(line) {
			continue
		}

		if strings.ContainsAny(line, "|<>;&`\\") || strings.Contains(line, "$(") || strings.Contains(line, " #") {
			continue
		}

		lines[i] = line + " | " + batCmd
	}

	return strings.Join(lines, "\n")
}

// RunShellScript runs a shell script in a given directory
func RunShellScript(basePath string, script string, opts ...Option) error {
	var o options
	for _, opt := range opts {
		opt(&o)
	}

	for _, rewrite := range o.rewrites {
		script = rewrite(script)
	}

	ctx, cancel := context.WithCancel(context.Background())

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-signalChan
		cancel()
		<-signalChan
		os.Exit(1)
	}()

	cwd := os.Getenv("PWD")
	defer os.Chdir(cwd)

	err := os.Chdir(basePath)
	if err != nil {
		return err
	}

	tmpFile, err := os.Create("tmp.sh")
	if err != nil {
		return err
	}
	defer tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(script)
	if err != nil {
		return err
	}

	cmd := exec.CommandContext(ctx, "bash", "-e", "-x", tmpFile.Name())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Start()
	if err != nil {
		return err
	}

	defer cmd.Process.Signal(syscall.SIGTERM)
	// send group signal to all processes in the process group
	defer syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)

	err = cmd.Wait()
	if err != nil {
		return err
	}
	return nil
}
