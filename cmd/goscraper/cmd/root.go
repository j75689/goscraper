package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/j75689/goscraper/internal/config"
	"github.com/j75689/goscraper/internal/exporter"
	"github.com/j75689/goscraper/internal/logger"
	"github.com/j75689/goscraper/internal/scheduler"
	"github.com/spf13/cobra"
)

var (
	configPath string
	output     string
	destFile   string
	taskID     string
	verbose    int
	Version    = "dev"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "goscraper",
	Version: Version,
	Short:   "GopherScraper is a multi-mode cross-format crawler",
	Long: `GopherScraper allows you to extract structured data from HTML, JSON, XML, and YAML
using a single declarative configuration file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 1. Initialize Logger
		if err := logger.Init(verbose); err != nil {
			return fmt.Errorf("failed to initialize logger: %w", err)
		}
		defer logger.Sync()

		logger.Log.Infow("Starting GopherScraper", "version", "v1.0")

		if configPath == "" {
			return fmt.Errorf("config file is required (use --config)")
		}

		// 2. Load Configuration
		logger.Log.Debugw("Loading configuration", "path", configPath)
		cfg, err := config.Load(configPath)
		if err != nil {
			logger.Log.Errorw("Failed to load config", "error", err)
			return err
		}

		if taskID != "" {
			var filteredTasks []config.TaskConfig
			for _, t := range cfg.Tasks {
				if t.TaskID == taskID {
					filteredTasks = append(filteredTasks, t)
					break
				}
			}
			if len(filteredTasks) == 0 {
				return fmt.Errorf("task ID '%s' not found in configuration", taskID)
			}
			cfg.Tasks = filteredTasks
		}

		logger.Log.Infow("Configuration loaded successfully", 
			"total_tasks", len(cfg.Tasks),
			"global_concurrency", cfg.Global.MaxConcurrency,
		)

		// 3. Graceful Shutdown Context
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		// 4. Initialize and Start Scheduler
		logger.Log.Info("Milestone 2: Initializing Scheduler and Downloader...")
		sched := scheduler.New(cfg)
		sched.Start(ctx)

		// Block until all tasks are done or context is cancelled
		sched.Wait()

		// 5. Export Results
		results := sched.GetResults()
		logger.Log.Infow("Exporting results", "total_items", len(results), "format", output, "dest", destFile)
		
		if err := exporter.Export(results, output, destFile); err != nil {
			logger.Log.Errorw("Failed to export results", "error", err)
			return err
		}

		logger.Log.Info("Scraping process completed successfully.")
		return nil


	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringVarP(&configPath, "config", "c", "", "Path to the YAML configuration file (Required)")
	rootCmd.Flags().StringVarP(&output, "output", "o", "json", "Output format (json, yaml)")
	rootCmd.Flags().StringVarP(&destFile, "file", "f", "", "Output file path (default: stdout)")
	rootCmd.Flags().StringVarP(&taskID, "task", "t", "", "Run only a specific task ID")
	rootCmd.Flags().CountVarP(&verbose, "verbose", "v", "Enable verbose logging (e.g., -v for info, -vv for debug)")

	_ = rootCmd.MarkFlagRequired("config")
}
