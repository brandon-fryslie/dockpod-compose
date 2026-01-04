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
	"os"
	"runtime"
	"runtime/pprof"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
	"github.com/komuw/meli"
	yaml "gopkg.in/yaml.v3"

	"golang.org/x/sync/errgroup"
)

/* DOCS:
1. https://godoc.org/github.com/moby/moby/client
2. https://docs.docker.com/engine/api/latest
*/

var version string

// Cli parses input from stdin
func Cli() (showVersion, followLogs, rebuild bool, dockerComposeFile string, cpuprofile, memprofile string) {
	// TODO; use a more sensible cli lib.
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
		return true, followLogs, rebuild, "", cpuprofile, memprofile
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

	return false, followLogs, rebuild, dockerComposeFile, cpuprofile, memprofile
}

// dockerClientWrapper wraps the Docker client to adapt to our APIclient interface
// The new Docker SDK's ContainerCreate takes an extra platform parameter that we don't use
type dockerClientWrapper struct {
	cli *client.Client
}

func (w *dockerClientWrapper) ImagePull(ctx context.Context, ref string, options image.PullOptions) (io.ReadCloser, error) {
	return w.cli.ImagePull(ctx, ref, options)
}

func (w *dockerClientWrapper) ImageBuild(ctx context.Context, buildContext io.Reader, options types.ImageBuildOptions) (types.ImageBuildResponse, error) {
	return w.cli.ImageBuild(ctx, buildContext, options)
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

func (w *dockerClientWrapper) NetworkCreate(ctx context.Context, name string, options network.CreateOptions) (network.CreateResponse, error) {
	return w.cli.NetworkCreate(ctx, name, options)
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
	showVersion, followLogs, rebuild, dockerComposeFile, cpuprofile, memprofile := Cli()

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
		os.Exit(0)
	}

	data, err := os.ReadFile(dockerComposeFile)
	if err != nil {
		e := fmt.Errorf("unable to read docker-compose file: %w", err)
		log.Fatalf("%+v", e)
	}

	var dockerCyaml meli.DockerComposeConfig
	err = yaml.Unmarshal([]byte(data), &dockerCyaml)
	if err != nil {
		e := fmt.Errorf("unable to unmarshal docker-compose file contents: %w", err)
		log.Fatalf("%+v", e)
	}

	ctx := context.Background()
	dockerCli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		e := fmt.Errorf("unable to intialize docker client: %w", err)
		log.Fatalf("%+v", e)
	}
	defer dockerCli.Close()

	// Wrap the Docker client to adapt to our APIclient interface
	cli := &dockerClientWrapper{cli: dockerCli}

	currentDir, err := os.Getwd()
	if err != nil {
		e := fmt.Errorf("unable to get the current working directory: %w", err)
		log.Fatalf("%+v", e)
	}
	networkName := "meli_network_" + getCwdName(currentDir)
	networkID, err := meli.GetNetwork(ctx, networkName, cli)
	if err != nil {
		log.Fatalf("%+v", err)
	}
	meli.LoadAuth()

	// Create top level volumes, if any
	if len(dockerCyaml.Volumes) > 0 {
		for k := range dockerCyaml.Volumes {
			// TODO we need to synchronise here else we'll get a race
			// but I think we can get away for now because:
			// 1. there are on average a lot more containers in a compose file
			// than volumes, so the sync in the for loop for containers is enough
			// 2. since we intend to stream logs as containers run(see; issues/24);
			// then meli will be up long enough for the volume creation goroutines to have finished.
			go meli.CreateDockerVolume(ctx, cli, "meli_"+k, "local", os.Stdout)
		}
	}

	var eg errgroup.Group
	for k, v := range dockerCyaml.Services {
		// use dotted filepath. make it also work for windows
		r := strings.NewReplacer("/", ".", ":", ".", "\\", ".")
		dotFormattedCurrentDir := r.Replace(currentDir)
		v.Labels = append(v.Labels, fmt.Sprintf("meli_service=meli_%s%s", k, dotFormattedCurrentDir))

		dc := &meli.DockerContainer{
			ServiceName:       k,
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
			err := startComposeServices(ctx, cli, dc)
			return err
		})
	}
	err = eg.Wait()
	if err != nil {
		log.Fatalf("\n\t %+v", err)
	}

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
		f.Close()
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

	if len(dc.ComposeService.Image) > 0 {
		err := meli.PullDockerImage(ctx, cli, dc)
		if err != nil {
			return err
		}
	}
	alreadyCreated, _, err := meli.CreateContainer(ctx, cli, dc)
	if err != nil {
		return err
	}

	if !alreadyCreated {
		err = meli.ConnectNetwork(ctx, cli, dc)
		if err != nil {
			return err
		}
	}

	err = meli.ContainerStart(ctx, cli, dc)
	if err != nil {
		return err
	}

	err = meli.ContainerLogs(ctx, cli, dc)
	if err != nil {
		return err
	}

	return nil
}

func getCwdName(path string) string {
	//TODO: investigate if this will work cross platform
	// it might be  :unable to handle paths in windows OS
	f := func(c rune) bool {
		return c == 47 // 47 is the '/' character
	}
	pathSlice := strings.FieldsFunc(path, f)
	return pathSlice[len(pathSlice)-1]
}
