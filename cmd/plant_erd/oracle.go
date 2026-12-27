//go:build linux || darwin || windows

package main

import (
	"context"

	"github.com/cockroachdb/errors"
	"github.com/sue445/plant_erd/adapter/oracle"
	"github.com/sue445/plant_erd/cmd"
	"github.com/sue445/plant_erd/lib"
	"github.com/urfave/cli/v3"
)

func addOracleCommand(command *cli.Command, generator *lib.ErdGenerator) {
	oracleConfig := oracle.NewConfig()
	commonFlags := cmd.CreateCliCommonFlags(generator)
	command.Commands = append(command.Commands, &cli.Command{
		Name:    "oracle",
		Aliases: []string{"o"},
		Usage:   "Generate ERD from Oracle",
		Flags: append(
			commonFlags,
			&cli.StringFlag{
				Name:        "user",
				Usage:       "Oracle `USER`",
				Required:    true,
				Destination: &oracleConfig.Username,
			},
			&cli.StringFlag{
				Name:        "password",
				Usage:       "Oracle `PASSWORD`",
				Required:    false,
				Destination: &oracleConfig.Password,
				Sources:     cli.EnvVars("ORACLE_PASSWORD"),
			},
			&cli.StringFlag{
				Name:        "host",
				Usage:       "Oracle `HOST`",
				Required:    false,
				Destination: &oracleConfig.Host,
				Value:       "localhost",
			},
			&cli.IntFlag{
				Name:        "port",
				Usage:       "Oracle `PORT`",
				Required:    false,
				Destination: &oracleConfig.Port,
				Value:       1521,
			},
			&cli.StringFlag{
				Name:        "service",
				Usage:       "Oracle `SERVICE` name",
				Required:    true,
				Destination: &oracleConfig.ServiceName,
			},
		),
		Action: func(_ context.Context, _ *cli.Command) error {
			adapter, closeDatabase, err := oracle.NewAdapter(oracleConfig)

			if err != nil {
				return errors.WithStack(err)
			}

			defer closeDatabase() //nolint:errcheck

			schema, err := lib.LoadSchema(adapter)
			if err != nil {
				return errors.WithStack(err)
			}

			return generator.Run(schema) //nolint:errcheck
		},
	})
}
