package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/pmdroid/overwhelmer/internal/loader"
	"github.com/pmdroid/overwhelmer/internal/registry"
	"github.com/pmdroid/overwhelmer/pkg/config"
	"github.com/pmdroid/overwhelmer/pkg/core"
	"github.com/rs/zerolog/log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	var (
		configFile  = flag.String("config", "", "Path to configuration file")
		listPlugins = flag.Bool("list-plugins", false, "List available plugins")
	)
	flag.Parse()

	if *listPlugins {
		listAvailablePlugins()
		return
	}

	if *configFile == "" {
		log.
			Fatal().
			Msg("--config flag is required")
	}

	cfg, err := config.LoadFromFile(*configFile)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Error loading configuration")
	}

	pluginRegistry := registry.NewPluginRegistry()
	pluginLoader := loader.NewDefaultPluginLoader()

	builtins := pluginLoader.LoadBuiltins()
	for name, plugin := range builtins {
		err := pluginRegistry.Register(name, plugin)
		if err != nil {
			log.
				Fatal().
				Err(err).
				Str("plugin", name).
				Msg("Error registering plugin")
		}
	}

	plugin, err := pluginRegistry.Get(cfg.Plugin)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Str("plugin", cfg.Plugin).
			Msg("Error retrieving plugin")
		return
	}

	dataProcessor, err := core.NewProcessor(cfg.Data)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Str("format", cfg.Data.Format).
			Str("source", cfg.Data.Source).
			Msg("Failed to process data")
	}

	if err := dataProcessor.Validate(); err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Data validation failed")
	}

	pluginConfig := cfg.GetPluginConfig(plugin.Name())
	err = plugin.Configure(pluginConfig)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Error configuring plugin")
	}

	log.Info().
		Str("source", cfg.Data.Source).
		Str("format", cfg.Data.Format).
		Msg("Loaded data items")

	metricsCollector := core.NewMetricsCollector()
	reporter, err := core.CreateReporter(cfg.Metrics.Reporter, cfg.Metrics.Interval, cfg, metricsCollector)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Str("reporter", cfg.Metrics.Reporter).
			Msg("Error creating reporter")
	}

	ctx, cancel := context.WithCancel(context.Background())

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		cancel()
	}()

	engine := core.NewEngine(cfg, plugin, dataProcessor.GetData(), metricsCollector, reporter)
	err = engine.Run(ctx)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Error running load test")

		return
	}

	if err := reporter.Report(); err != nil {
		log.
			Error().
			Err(err).
			Msg("Failed to generate final report")
	}

	errorBreakdown := metricsCollector.GetErrorBreakdown()
	if len(errorBreakdown) > 0 {
		for errorType, count := range errorBreakdown {
			log.
				Warn().
				Str("component", "error_breakdown").
				Str("error_type", errorType).
				Int64("count", count).
				Msg("Error occurred during load test")
		}
	}

	err = plugin.Cleanup(ctx)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Error cleaning up plugin")
	}
}

func listAvailablePlugins() {
	pluginLoader := loader.NewDefaultPluginLoader()
	builtins := pluginLoader.LoadBuiltins()

	fmt.Printf("Available Built-in Plugins:\n")
	for name, plugin := range builtins {
		fmt.Printf("  - %s: %s\n", name, plugin.Description())
	}
}
