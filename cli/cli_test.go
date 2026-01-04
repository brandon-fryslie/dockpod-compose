package main

import (
	"flag"
	"os"
	"testing"
)

// resetFlags resets flag state between tests
func resetFlags() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
}

func TestCli_ValidFlagsDefault(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up"}

	showVersion, followLogs, rebuild, dockerComposeFile, logLevel, logFormat, cpuprofile, memprofile := Cli()

	if showVersion {
		t.Error("Expected showVersion to be false with -up flag")
	}
	if !followLogs {
		t.Error("Expected followLogs to be true by default (no -d flag)")
	}
	if rebuild {
		t.Error("Expected rebuild to be false by default (no -build flag)")
	}
	if dockerComposeFile != "docker-compose.yml" {
		t.Errorf("Expected default docker-compose.yml, got %s", dockerComposeFile)
	}
	if logLevel != "info" {
		t.Errorf("Expected default log level 'info', got %s", logLevel)
	}
	if logFormat != "text" {
		t.Errorf("Expected default log format 'text', got %s", logFormat)
	}
	if cpuprofile != "" {
		t.Errorf("Expected empty cpuprofile, got %s", cpuprofile)
	}
	if memprofile != "" {
		t.Errorf("Expected empty memprofile, got %s", memprofile)
	}
}

func TestCli_VersionFlag(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-version"}

	showVersion, _, _, dockerComposeFile, _, _, _, _ := Cli()

	if !showVersion {
		t.Error("Expected showVersion to be true with -version flag")
	}
	if dockerComposeFile != "" {
		t.Errorf("Expected empty dockerComposeFile with -version, got %s", dockerComposeFile)
	}
}

func TestCli_VersionFlagShort(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-v"}

	showVersion, _, _, _, _, _, _, _ := Cli()

	if !showVersion {
		t.Error("Expected showVersion to be true with -v flag")
	}
}

func TestCli_DetachedMode(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-d"}

	_, followLogs, _, _, _, _, _, _ := Cli()

	if followLogs {
		t.Error("Expected followLogs to be false with -d flag")
	}
}

func TestCli_BuildFlag(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-build"}

	_, _, rebuild, _, _, _, _, _ := Cli()

	if !rebuild {
		t.Error("Expected rebuild to be true with -build flag")
	}
}

func TestCli_CustomComposeFile(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-f", "custom-compose.yml"}

	_, _, _, dockerComposeFile, _, _, _, _ := Cli()

	if dockerComposeFile != "custom-compose.yml" {
		t.Errorf("Expected dockerComposeFile to be 'custom-compose.yml', got %s", dockerComposeFile)
	}
}

func TestCli_LogLevelDebug(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-log-level", "debug"}

	_, _, _, _, logLevel, _, _, _ := Cli()

	if logLevel != "debug" {
		t.Errorf("Expected log level 'debug', got %s", logLevel)
	}
}

func TestCli_LogLevelWarn(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-log-level", "warn"}

	_, _, _, _, logLevel, _, _, _ := Cli()

	if logLevel != "warn" {
		t.Errorf("Expected log level 'warn', got %s", logLevel)
	}
}

func TestCli_LogLevelError(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-log-level", "error"}

	_, _, _, _, logLevel, _, _, _ := Cli()

	if logLevel != "error" {
		t.Errorf("Expected log level 'error', got %s", logLevel)
	}
}

func TestCli_LogFormatJSON(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-log-format", "json"}

	_, _, _, _, _, logFormat, _, _ := Cli()

	if logFormat != "json" {
		t.Errorf("Expected log format 'json', got %s", logFormat)
	}
}

func TestCli_CPUProfile(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-cpuprofile", "cpu.prof"}

	_, _, _, _, _, _, cpuprofile, _ := Cli()

	if cpuprofile != "cpu.prof" {
		t.Errorf("Expected cpuprofile 'cpu.prof', got %s", cpuprofile)
	}
}

func TestCli_MemProfile(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-memprofile", "mem.prof"}

	_, _, _, _, _, _, _, memprofile := Cli()

	if memprofile != "mem.prof" {
		t.Errorf("Expected memprofile 'mem.prof', got %s", memprofile)
	}
}

func TestCli_CombinedFlags(t *testing.T) {
	resetFlags()
	os.Args = []string{"meli", "-up", "-d", "-build", "-f", "test.yml", "-log-level", "debug", "-log-format", "json"}

	showVersion, followLogs, rebuild, dockerComposeFile, logLevel, logFormat, _, _ := Cli()

	if showVersion {
		t.Error("Expected showVersion to be false")
	}
	if followLogs {
		t.Error("Expected followLogs to be false with -d")
	}
	if !rebuild {
		t.Error("Expected rebuild to be true with -build")
	}
	if dockerComposeFile != "test.yml" {
		t.Errorf("Expected dockerComposeFile 'test.yml', got %s", dockerComposeFile)
	}
	if logLevel != "debug" {
		t.Errorf("Expected log level 'debug', got %s", logLevel)
	}
	if logFormat != "json" {
		t.Errorf("Expected log format 'json', got %s", logFormat)
	}
}

func TestInitLogger_DebugLevel(t *testing.T) {
	// Should not panic
	initLogger("debug", "text")
}

func TestInitLogger_InfoLevel(t *testing.T) {
	// Should not panic
	initLogger("info", "text")
}

func TestInitLogger_WarnLevel(t *testing.T) {
	// Should not panic
	initLogger("warn", "text")
}

func TestInitLogger_ErrorLevel(t *testing.T) {
	// Should not panic
	initLogger("error", "text")
}

func TestInitLogger_InvalidLevel(t *testing.T) {
	// Should default to info, not panic
	initLogger("invalid", "text")
}

func TestInitLogger_JSONFormat(t *testing.T) {
	// Should not panic
	initLogger("info", "json")
}

func TestInitLogger_TextFormat(t *testing.T) {
	// Should not panic
	initLogger("info", "text")
}

func TestInitLogger_InvalidFormat(t *testing.T) {
	// Should default to text, not panic
	initLogger("info", "invalid")
}

func TestInitLogger_MixedCase(t *testing.T) {
	// Should handle case-insensitive input
	initLogger("DEBUG", "JSON")
}

func TestGetCwdName_UnixPath(t *testing.T) {
	path := "/home/user/projects/myapp"
	result := getCwdName(path)
	expected := "myapp"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestGetCwdName_RootPath(t *testing.T) {
	path := "/myapp"
	result := getCwdName(path)
	expected := "myapp"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestGetCwdName_DeepPath(t *testing.T) {
	path := "/var/www/html/sites/example.com/app"
	result := getCwdName(path)
	expected := "app"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}
