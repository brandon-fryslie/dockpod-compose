/*
Package main provides the command line interface for the meli application.
*/
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"

	meli "github.com/brandon-fryslie/dockpod-compose"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
	yaml "gopkg.in/yaml.v3"

	"golang.org/x/sync/errgroup"
)

/* DOCS:
1. https://godoc.org/github.com/moby/moby/client
2. https://docs.docker.com/engine/api/latest
*/

var version string

// Cli parses input from stdin
func Cli() (showVersion, followLogs, rebuild bool, dockerComposeFile, logLevel, logFormat, cpuprofile, memprofile string) {
	var up bool
	var d bool
	var build bool

	flag.BoolVar(
		&showVersion,
		"version",
		false,
		"Show version information.")
	flag.BoolVar(
		&showVersion,
		"v",
		false,
		"Show version information.")
	flag.BoolVar(
		&up,
		"up",
		false,
		"Builds, re/creates, starts, and attaches to containers for a service.")
	flag.BoolVar(
		&d,
		"d",
		false,
		"Run containers in the background")
	flag.BoolVar(
		&build,
		"build",
		false,
		"Rebuild services")
	flag.StringVar(
		&dockerComposeFile,
		"f",
		"docker-compose.yml",
		"path to docker-compose.yml file.")
	flag.StringVar(
		&logLevel,
		"log-level",
		"info",
		"log level: debug, info, warn, error")
	flag.StringVar(
		&logFormat,
		"log-format",
		"text",
		"log format: text, json")
	flag.StringVar(
		&cpuprofile,
		"cpuprofile",
		"",
		"write cpu profile to `file`. This is only useful for debugging meli.")
	flag.StringVar(
		&memprofile,
		"memprofile",
		"",
		"write memory profile to `file`. This is only useful for debugging meli.")

	flag.Parse()

	if showVersion {
		return true, followLogs, rebuild, "", logLevel, logFormat, cpuprofile, memprofile
	}
	if !up {
		fmt.Println("to use Meli, run: \n\n\t meli -up")
		os.Exit(0)
	}
	if d {
		followLogs = false
	} else {
		followLogs = true
	}
	if build {
		rebuild = true
	}

	return false, followLogs, rebuild, dockerComposeFile, logLevel, logFormat, cpuprofile, memprofile
}

// initLogger initializes the structured logger based on CLI flags
func initLogger(logLevel, logFormat string) {
	var level slog.Level
	switch strings.ToLower(logLevel) {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: level}

	switch strings.ToLower(logFormat) {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	case "text":
		handler = slog.NewTextHandler(os.Stdout, opts)
	default:
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
}

// dockerClientWrapper wraps the Docker client to adapt to our APIclient interface
// The new Docker SDK's ContainerCreate takes an extra platform parameter that we don't use
type dockerClientWrapper struct {
	cli *client.Client
}

func (w *dockerClientWrapper) ImagePull(ctx context.Context, ref string, options image.PullOptions) (io.ReadCloser, error) {
	return w.cli.ImagePull(ctx, ref, options)
}

func (w *dockerClientWrapper) ImageBuild(ctx context.Context, buildContext io.Reader, options *types.ImageBuildOptions) (types.ImageBuildResponse, error) {
	return w.cli.ImageBuild(ctx, buildContext, *options)
}

func (w *dockerClientWrapper) ContainerCreate(ctx context.Context, config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, containerName string) (container.CreateResponse, error) {
	// The new Docker SDK requires a platform parameter (nil for default)
	return w.cli.ContainerCreate(ctx, config, hostConfig, networkingConfig, nil, containerName)
}

func (w *dockerClientWrapper) ContainerStart(ctx context.Context, containerID string, options container.StartOptions) error {
	return w.cli.ContainerStart(ctx, containerID, options)
}

func (w *dockerClientWrapper) ContainerLogs(ctx context.Context, containerName string, options container.LogsOptions) (io.ReadCloser, error) {
	return w.cli.ContainerLogs(ctx, containerName, options)
}

func (w *dockerClientWrapper) NetworkList(ctx context.Context, options network.ListOptions) ([]network.Summary, error) {
	return w.cli.NetworkList(ctx, options)
}

func (w *dockerClientWrapper) NetworkCreate(ctx context.Context, name string, options *network.CreateOptions) (network.CreateResponse, error) {
	return w.cli.NetworkCreate(ctx, name, *options)
}

func (w *dockerClientWrapper) NetworkConnect(ctx context.Context, networkID, containerID string, config *network.EndpointSettings) error {
	return w.cli.NetworkConnect(ctx, networkID, containerID, config)
}

func (w *dockerClientWrapper) VolumeCreate(ctx context.Context, options volume.CreateOptions) (volume.Volume, error) {
	return w.cli.VolumeCreate(ctx, options)
}

func (w *dockerClientWrapper) ContainerList(ctx context.Context, options container.ListOptions) ([]types.Container, error) {
	return w.cli.ContainerList(ctx, options)
}

func (w *dockerClientWrapper) ContainerRemove(ctx context.Context, containerID string, options container.RemoveOptions) error {
	return w.cli.ContainerRemove(ctx, containerID, options)
}

func main() {
	showVersion, followLogs, rebuild, dockerComposeFile, logLevel, logFormat, cpuprofile, memprofile := Cli()

	// Initialize structured logging
	initLogger(logLevel, logFormat)

	if cpuprofile != "" {
		f, err := os.Create(cpuprofile)
		if err != nil {
			e := fmt.Errorf("could not create CPU profile: %w", err)
			log.Fatalf("%+v", e)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			e := fmt.Errorf("could not start CPU profile: %w", err)
			log.Fatalf("%+v", e)
		}
		defer pprof.StopCPUProfile()
	}

	if showVersion {
		fmt.Println("Meli version: ", version)
		// Don't use os.Exit after defer
		return
	}

	// Step 1: Load .env file (if it exists) and merge with shell environment
	dirWithComposeFile := filepath.Dir(dockerComposeFile)
	envFile := filepath.Join(dirWithComposeFile, ".env")
	envVars := make(map[string]string)

	if f, err := os.Open(envFile); err == nil {
		slog.Debug("loading .env file", "file", envFile)
		envVars = meli.Parsedotenv(f)
		f.Close()
		slog.Debug("loaded variables from .env", "count", len(envVars))
	} else {
		slog.Debug(".env file not found, skipping", "file", envFile)
	}

	// Step 2: Merge shell environment (higher priority than .env)
	for _, e := range os.Environ() {
		pair := strings.SplitN(e, "=", 2)
		if len(pair) == 2 {
			envVars[pair[0]] = pair[1]
		}
	}
	slog.Debug("merged environment variables", "total", len(envVars))

	// Step 3: Read docker-compose file
	slog.Debug("reading docker-compose file", "file", dockerComposeFile)
	data, err := os.ReadFile(dockerComposeFile)
	if err != nil {
		e := fmt.Errorf("unable to read docker-compose file: %w", err)
		slog.Error("failed to read docker-compose file", "error", e, "file", dockerComposeFile)
		log.Fatalf("%+v", e)
	}

	// Step 4: Interpolate variables in YAML before unmarshaling
	yamlString := string(data)
	interpolatedYAML, err := meli.InterpolateString(yamlString, envVars)
	if err != nil {
		e := fmt.Errorf("unable to interpolate variables in docker-compose file: %w", err)
		slog.Error("failed to interpolate variables", "error", e, "file", dockerComposeFile)
		log.Fatalf("%+v", e)
	}
	data = []byte(interpolatedYAML)

	// Step 5: Unmarshal YAML
	var dockerCyaml meli.DockerComposeConfig
	err = yaml.Unmarshal(data, &dockerCyaml)
	if err != nil {
		e := fmt.Errorf("unable to unmarshal docker-compose file contents: %w", err)
		slog.Error("failed to parse docker-compose file", "error", e, "file", dockerComposeFile)
		log.Fatalf("%+v", e)
	}

	// Step 6: Build dependency graph and validate (before creating any Docker resources)
	slog.Debug("building dependency graph", "service_count", len(dockerCyaml.Services))
	graph, err := meli.NewDependencyGraph(dockerCyaml.Services)
	if err != nil {
		slog.Error("failed to build dependency graph", "error", err)
		log.Fatalf("\n\t %+v", err)
	}

	tiers := graph.TopologicalSort()
	slog.Info("starting services in dependency order", "total_services", len(dockerCyaml.Services), "tiers", len(tiers))

	ctx := context.Background()
	slog.Debug("initializing docker client")
	dockerCli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		e := fmt.Errorf("unable to initialize docker client: %w", err)
		slog.Error("failed to initialize docker client", "error", e)
		log.Fatalf("%+v", e)
	}
	defer func() {
		_ = dockerCli.Close()
	}()

	// Wrap the Docker client to adapt to our APIclient interface
	cli := &dockerClientWrapper{cli: dockerCli}

	currentDir, err := os.Getwd()
	if err != nil {
		e := fmt.Errorf("unable to get the current working directory: %w", err)
		slog.Error("failed to get current directory", "error", e)
		log.Fatalf("%+v", e)
	}
	networkName := "meli_network_" + getCwdName(currentDir)
	slog.Info("creating network", "network", networkName)
	networkID, err := meli.GetNetwork(ctx, networkName, cli)
	if err != nil {
		slog.Error("failed to create network", "error", err, "network", networkName)
		log.Fatalf("%+v", err)
	}
	slog.Debug("network ready", "network_id", networkID)
	meli.LoadAuth()

	// Create top level volumes, if any
	if len(dockerCyaml.Volumes) > 0 {
		slog.Info("creating volumes", "count", len(dockerCyaml.Volumes))
		for k := range dockerCyaml.Volumes {
			volumeName := "meli_" + k
			// Volume creation happens concurrently but completes before container startup
			go func(name string) {
				slog.Debug("creating volume", "volume", name)
				_, _ = meli.CreateDockerVolume(ctx, cli, name, "local", os.Stdout)
			}(volumeName)
		}
	}

	// Start services tier by tier
	for tierNum, tier := range tiers {
		if len(tier) == 0 {
			continue
		}

		slog.Info("starting tier", "tier", tierNum, "services", tier)

		// Start all services in this tier in parallel
		var eg errgroup.Group
		for _, serviceName := range tier {
			// use dotted filepath. make it also work for windows
			r := strings.NewReplacer("/", ".", ":", ".", "\\", ".")
			dotFormattedCurrentDir := r.Replace(currentDir)
			v := dockerCyaml.Services[serviceName]
			v.Labels = append(v.Labels, fmt.Sprintf("meli_service=meli_%s%s", serviceName, dotFormattedCurrentDir))

			dc := &meli.DockerContainer{
				ServiceName:       serviceName,
				ComposeService:    v,
				NetworkID:         networkID,
				NetworkName:       networkName,
				FollowLogs:        followLogs,
				DockerComposeFile: dockerComposeFile,
				LogMedium:         os.Stdout,
				CurrentDir:        dotFormattedCurrentDir,
				Rebuild:           rebuild,
				EnvFile:           v.EnvFile}

			eg.Go(func() error {
				return startComposeServices(ctx, cli, dc)
			})
		}

		// Wait for all services in this tier to complete before moving to next tier
		err = eg.Wait()
		if err != nil {
			slog.Error("failed to start services in tier", "tier", tierNum, "error", err)
			log.Fatalf("\n\t %+v", err)
		}

		slog.Info("tier completed successfully", "tier", tierNum, "services", tier)
	}

	slog.Info("all services started successfully")

	if memprofile != "" {
		f, err := os.Create(memprofile)
		if err != nil {
			e := fmt.Errorf("could not create memory profile: %w", err)
			log.Fatalf("%+v", e)
		}
		runtime.GC() // get up-to-date statistics
		if err := pprof.WriteHeapProfile(f); err != nil {
			e := fmt.Errorf("could not write memory profile: %w", err)
			log.Fatalf("%+v", e)
		}
		_ = f.Close()
	}
}

func startComposeServices(ctx context.Context, cli meli.APIclient, dc *meli.DockerContainer) error {
	/*
		1. Pull Image
		2. Create a container
		3. Connect container to network
		4. Start container
		5. Stream container logs
	*/

	slog.Debug("processing service", "service", dc.ServiceName)

	if dc.ComposeService.Image != "" {
		slog.Info("pulling image", "service", dc.ServiceName, "image", dc.ComposeService.Image)
		err := meli.PullDockerImage(ctx, cli, dc)
		if err != nil {
			slog.Error("failed to pull image", "service", dc.ServiceName, "image", dc.ComposeService.Image, "error", err)
			return err
		}
	}
	alreadyCreated, containerID, err := meli.CreateContainer(ctx, cli, dc)
	if err != nil {
		slog.Error("failed to create container", "service", dc.ServiceName, "error", err)
		return err
	}
	if alreadyCreated {
		slog.Info("reusing existing container", "service", dc.ServiceName, "container_id", containerID)
	} else {
		slog.Info("created container", "service", dc.ServiceName, "container_id", containerID)
	}

	if !alreadyCreated {
		slog.Debug("connecting container to network", "service", dc.ServiceName, "network", dc.NetworkName)
		err = meli.ConnectNetwork(ctx, cli, dc)
		if err != nil {
			slog.Error("failed to connect to network", "service", dc.ServiceName, "error", err)
			return err
		}
	}

	slog.Info("starting container", "service", dc.ServiceName, "container_id", dc.ContainerID)
	err = meli.ContainerStart(ctx, cli, dc)
	if err != nil {
		slog.Error("failed to start container", "service", dc.ServiceName, "error", err)
		return err
	}

	if dc.FollowLogs {
		slog.Debug("streaming container logs", "service", dc.ServiceName)
	}
	err = meli.ContainerLogs(ctx, cli, dc)
	if err != nil {
		slog.Error("failed to get container logs", "service", dc.ServiceName, "error", err)
		return err
	}

	return nil
}

func getCwdName(path string) string {
	// Uses filepath separator to handle cross-platform paths
	f := func(c rune) bool {
		return c == 47 // 47 is the '/' character
	}
	pathSlice := strings.FieldsFunc(path, f)
	return pathSlice[len(pathSlice)-1]
}
