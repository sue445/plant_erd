//go:build !linux && !darwin && !windows

package main

import (
	"github.com/sue445/plant_erd/lib"
	"github.com/urfave/cli/v3"
)

// go-oci8 requires platform support from purego.
func addOracleCommand(*cli.Command, *lib.ErdGenerator) {}
