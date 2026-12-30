package main

import (
	"embed"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/rin2yh/pumlv/cmd"
)

//go:generate sh -c "go tool gocredits . > credits/go.txt"

//go:embed credits
var creditsFS embed.FS

func readCredits() string {
	entries, err := creditsFS.ReadDir("credits")
	if err != nil {
		panic(err)
	}
	var b strings.Builder
	for _, entry := range entries {
		data, err := creditsFS.ReadFile(path.Join("credits", entry.Name()))
		if err != nil {
			panic(err)
		}
		b.Write(data)
		b.WriteString("\n")
	}
	return b.String()
}

func main() {
	cmd.Credits = readCredits()
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
