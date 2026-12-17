package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func ensureCodegraph(absDest string) {
	ensureGitignoreEntry(absDest, ".codegraph/")

	if _, err := os.Stat(filepath.Join(absDest, ".codegraph")); err == nil {
		return
	}

	if _, err := exec.LookPath("codegraph"); err != nil {
		fmt.Println("note: codegraph CLI not found on PATH; install it and run 'codegraph init'")
		return
	}

	cmd := exec.Command("codegraph", "init")
	cmd.Dir = absDest
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: codegraph init failed: %v (%s)\n", err, strings.TrimSpace(stderr.String()))
		return
	}
	fmt.Println("✓ initialized .codegraph/")
}

func ensureGitignoreEntry(absDest string, entry string) {
	gitignorePath := filepath.Join(absDest, ".gitignore")
	existing, err := os.ReadFile(gitignorePath)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "warning: failed to read .gitignore: %v\n", err)
		return
	}

	content := string(existing)
	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == entry {
			return
		}
	}

	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += entry + "\n"

	if err := os.WriteFile(gitignorePath, []byte(content), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to update .gitignore: %v\n", err)
	}
}
