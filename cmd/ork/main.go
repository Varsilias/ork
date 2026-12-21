package main

import (
	"fmt"
	"os"

	"ork/internal/orchestration"
	"ork/internal/scaffold"
	"ork/pkg/logging"
	"ork/pkg/manifest"
	"ork/pkg/utils"
	"ork/pkg/version"

	"github.com/spf13/cobra"
)

// Logger is initialized in PersistentPreRunE
// because it depends on parsed flags and TTY detection.
var logger logging.Logger

func main() {
	var manifestPath string
	var cliParams []string
	var paramsFile string
	var isDebug bool
	var envID string
	var reapply bool
	var downOptions orchestration.DownOptions
	var inspectOptions orchestration.StateInspectOptions
	var initForce bool
	var initName string

	rootCmd := &cobra.Command{
		Use:           "ork",
		Short:         "ork — ephemeral sandbox orchestrator",
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	rootCmd.PersistentFlags().BoolVar(&isDebug, "debug", false, "Enable debug logging")

	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		isTTY := utils.IsTTY()

		zl, err := logging.NewRootZapLogger(isTTY, isDebug)
		if err != nil {
			return err
		}

		logger = logging.NewZapLogger(zl)

		return nil
	}

	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Create a starter ork manifest",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := scaffold.RunInit(scaffold.InitOptions{
				Path:  manifestPath,
				Name:  initName,
				Force: initForce,
			}); err != nil {
				return err
			}
			fmt.Printf("Created %s\n", manifestPath)
			return nil
		},
	}
	initCmd.PersistentFlags().StringVarP(&manifestPath, "file", "f", "ork.yaml", "Path to manifest")
	initCmd.PersistentFlags().StringVar(&initName, "name", "", "Project name (defaults to the manifest directory name)")
	initCmd.PersistentFlags().BoolVar(&initForce, "force", false, "Overwrite an existing manifest")

	upCmd := &cobra.Command{
		Use:   "up",
		Short: "Provision resources defined in manifest",
		RunE: func(cmd *cobra.Command, args []string) error {

			if err := utils.ValidateEnvID(envID); err != nil {
				return fmt.Errorf("invalid env-id: %w", err)
			}

			m, err := manifest.Load(manifestPath, logger)
			if err != nil {
				return err
			}
			params, err := LoadParameters(paramsFile, cliParams)
			if err != nil {
				return err
			}

			return orchestration.RunUpWithOptions(envID, m, logger.With(
				logging.Field{Key: "command", Value: "up"},
				logging.Field{Key: "manifest", Value: manifestPath},
			), params.Merge(), orchestration.UpOptions{
				Reapply: reapply,
			})
		},
	}

	upCmd.PersistentFlags().StringVarP(&manifestPath, "file", "f", "ork.yaml", "Path to manifest")
	upCmd.PersistentFlags().StringArrayVar(&cliParams, "param", []string{}, "Secret in key=value format (repeatable)")
	upCmd.PersistentFlags().StringVar(&paramsFile, "params-file", "", "Path to YAML or env params file")
	upCmd.PersistentFlags().StringVarP(&envID, "env-id", "e", "", "Environment ID")
	upCmd.PersistentFlags().BoolVar(&reapply, "reapply", false, "Re-run apply for components already marked applied")
	_ = upCmd.MarkPersistentFlagRequired("env-id")

	downCmd := &cobra.Command{
		Use:   "down",
		Short: "Tear down resources from last run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := utils.ValidateEnvID(envID); err != nil {
				return fmt.Errorf("invalid env-id: %w", err)
			}

			m, err := manifest.Load(manifestPath, logger)
			if err != nil {
				return err
			}
			params, err := LoadParameters(paramsFile, cliParams)
			if err != nil {
				return err
			}
			return orchestration.RunDownWithOptions(envID, m, logger.With(
				logging.Field{Key: "command", Value: "down"},
				logging.Field{Key: "manifest", Value: manifestPath},
			), params.Merge(), downOptions)
		},
	}
	downCmd.PersistentFlags().StringVarP(&manifestPath, "file", "f", "ork.yaml", "Path to manifest")
	downCmd.PersistentFlags().StringArrayVar(&cliParams, "param", []string{}, "Secret in key=value format (repeatable)")
	downCmd.PersistentFlags().StringVar(&paramsFile, "params-file", "", "Path to YAML or env params file")
	downCmd.PersistentFlags().StringVarP(&envID, "env-id", "e", "", "Environment ID")
	downCmd.PersistentFlags().BoolVar(&downOptions.IgnoreNotFound, "ignore-not-found", false, "Succeed if the environment has no saved state")
	downCmd.PersistentFlags().BoolVar(&downOptions.Force, "force", false, "Continue past teardown failures, delete state, and report skipped failures")
	_ = downCmd.MarkPersistentFlagRequired("env-id")

	stateCmd := &cobra.Command{
		Use:   "state",
		Short: "Inspect and manage ork state",
	}

	stateInspectCmd := &cobra.Command{
		Use:   "inspect",
		Short: "Inspect persisted state for an environment",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := utils.ValidateEnvID(envID); err != nil {
				return fmt.Errorf("invalid env-id: %w", err)
			}

			m, err := manifest.Load(manifestPath, logger)
			if err != nil {
				return err
			}
			params, err := LoadParameters(paramsFile, cliParams)
			if err != nil {
				return err
			}

			if cmd.Flags().Changed("get") && inspectOptions.Get == "" {
				return fmt.Errorf("--get requires <component>.outputs.<name>")
			}
			inspectOptions.Writer = cmd.OutOrStdout()
			return orchestration.RunStateInspect(envID, m, logger.With(
				logging.Field{Key: "command", Value: "state inspect"},
				logging.Field{Key: "manifest", Value: manifestPath},
			), params.Merge(), inspectOptions)
		},
	}
	stateInspectCmd.PersistentFlags().StringVarP(&manifestPath, "file", "f", "ork.yaml", "Path to manifest")
	stateInspectCmd.PersistentFlags().StringArrayVar(&cliParams, "param", []string{}, "Secret in key=value format (repeatable)")
	stateInspectCmd.PersistentFlags().StringVar(&paramsFile, "params-file", "", "Path to YAML or env params file")
	stateInspectCmd.PersistentFlags().StringVarP(&envID, "env-id", "e", "", "Environment ID")
	stateInspectCmd.PersistentFlags().StringVarP(&inspectOptions.Output, "output", "o", "table", "Output format: table or json")
	stateInspectCmd.PersistentFlags().StringVar(&inspectOptions.Get, "get", "", "Print one saved output: <component>.outputs.<name>")
	stateInspectCmd.MarkFlagsMutuallyExclusive("get", "output")
	_ = stateInspectCmd.MarkPersistentFlagRequired("env-id")
	stateCmd.AddCommand(stateInspectCmd)

	environmentsCmd := &cobra.Command{
		Use:     "environments",
		Aliases: []string{"env"},
		Short:   "Discover environments from persisted state",
	}
	var listOptions orchestration.EnvironmentListOptions
	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List saved environments for this project",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := manifest.Load(manifestPath, logger)
			if err != nil {
				return err
			}
			params, err := LoadParameters(paramsFile, cliParams)
			if err != nil {
				return err
			}
			listOptions.Writer = cmd.OutOrStdout()
			return orchestration.RunEnvironmentList(cmd.Context(), m, logger.AsDebugLogger(), params.Merge(), listOptions)
		},
	}
	listCmd.Flags().StringVarP(&manifestPath, "file", "f", "ork.yaml", "Path to manifest")
	listCmd.Flags().StringArrayVar(&cliParams, "param", nil, "Manifest input in key=value format (repeatable)")
	listCmd.Flags().StringVar(&paramsFile, "params-file", "", "Path to YAML or env params file")
	listCmd.Flags().StringVarP(&listOptions.Output, "output", "o", "table", "Output format: table or json")
	listCmd.Flags().BoolVar(&listOptions.All, "all", false, "Include all projects in this state backend")
	environmentsCmd.AddCommand(listCmd)

	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version.String())
		},
	}

	rootCmd.AddCommand(initCmd, upCmd, downCmd, environmentsCmd, stateCmd, versionCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(rootCmd.ErrOrStderr(), err)
		os.Exit(1)
	}
}
