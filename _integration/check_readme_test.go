package main

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestReadme(t *testing.T) {
	tests := []struct {
		subCommand string
	}{
		{
			subCommand: "sqlite3",
		},
		{
			subCommand: "mysql",
		},
		{
			subCommand: "postgresql",
		},
		{
			subCommand: "oracle",
		},
	}

	readme := readFile("../README.md")
	for _, tt := range tests {
		t.Run(tt.subCommand, func(t *testing.T) {
			if tt.subCommand == "oracle" && runtime.GOOS != "linux" && runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
				t.Skip("Oracle is unavailable on this platform")
			}
			out, err := exec.Command("../bin/plant_erd", tt.subCommand, "--help").Output()

			if assert.NoError(t, err) {
				subCommandHelp := strings.TrimSpace(string(out))

				t.Logf("$ ../bin/plant_erd %s --help\n", tt.subCommand)
				fmt.Println(subCommandHelp)

				assert.Contains(t, readme, subCommandHelp)
			}
		})
	}
}

func readFile(file string) string {
	content, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}

	return string(content)
}
