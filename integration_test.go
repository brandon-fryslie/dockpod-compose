package meli

import (
	"testing"

	yaml "gopkg.in/yaml.v3"
)

// Test integration: YAML parsing with depends_on
func TestYAMLParsing_WithDependsOn(t *testing.T) {
	yamlContent := `
version: '3'
services:
  db:
    image: postgres:15
  api:
    image: nginx:latest
    depends_on:
      - db
`
	var config DockerComposeConfig
	err := yaml.Unmarshal([]byte(yamlContent), &config)
	if err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	if len(config.Services) != 2 {
		t.Errorf("expected 2 services, got %d", len(config.Services))
	}

	apiService, exists := config.Services["api"]
	if !exists {
		t.Fatal("api service not found")
	}

	if len(apiService.DependsOn) != 1 {
		t.Errorf("expected api to have 1 dependency, got %d", len(apiService.DependsOn))
	}

	if apiService.DependsOn[0] != "db" {
		t.Errorf("expected api to depend on db, got %s", apiService.DependsOn[0])
	}
}

// Test integration: Empty depends_on
func TestYAMLParsing_EmptyDependsOn(t *testing.T) {
	yamlContent := `
version: '3'
services:
  db:
    image: postgres:15
    depends_on: []
`
	var config DockerComposeConfig
	err := yaml.Unmarshal([]byte(yamlContent), &config)
	if err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	dbService, exists := config.Services["db"]
	if !exists {
		t.Fatal("db service not found")
	}

	if len(dbService.DependsOn) != 0 {
		t.Errorf("expected db to have 0 dependencies, got %d", len(dbService.DependsOn))
	}
}

// Test integration: Missing depends_on (backward compatibility)
func TestYAMLParsing_MissingDependsOn(t *testing.T) {
	yamlContent := `
version: '3'
services:
  db:
    image: postgres:15
  api:
    image: nginx:latest
`
	var config DockerComposeConfig
	err := yaml.Unmarshal([]byte(yamlContent), &config)
	if err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	dbService, exists := config.Services["db"]
	if !exists {
		t.Fatal("db service not found")
	}

	if len(dbService.DependsOn) != 0 {
		t.Errorf("expected db to have 0 dependencies, got %d", len(dbService.DependsOn))
	}

	apiService, exists := config.Services["api"]
	if !exists {
		t.Fatal("api service not found")
	}

	if len(apiService.DependsOn) != 0 {
		t.Errorf("expected api to have 0 dependencies, got %d", len(apiService.DependsOn))
	}
}

// Test integration: End-to-end with dependency graph
func TestIntegration_DependencyGraphFromYAML(t *testing.T) {
	yamlContent := `
version: '3'
services:
  db:
    image: postgres:15
  cache:
    image: redis:latest
  api:
    image: nginx:latest
    depends_on:
      - db
      - cache
  web:
    image: nginx:latest
    depends_on:
      - api
`
	var config DockerComposeConfig
	err := yaml.Unmarshal([]byte(yamlContent), &config)
	if err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	// Build dependency graph
	graph, err := NewDependencyGraph(config.Services)
	if err != nil {
		t.Fatalf("failed to build dependency graph: %v", err)
	}

	// Get tiers
	tiers := graph.TopologicalSort()

	// Verify tier structure
	if len(tiers) != 3 {
		t.Errorf("expected 3 tiers, got %d", len(tiers))
	}

	// Helper to check if slices have same elements
	sameElements := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		found := make(map[string]bool)
		for _, item := range a {
			found[item] = true
		}
		for _, item := range b {
			if !found[item] {
				return false
			}
		}
		return true
	}

	// Tier 0 should have db and cache
	if !sameElements(tiers[0], []string{"db", "cache"}) {
		t.Errorf("expected tier 0 to contain [db, cache], got %v", tiers[0])
	}

	// Tier 1 should have api
	if !sameElements(tiers[1], []string{"api"}) {
		t.Errorf("expected tier 1 to contain [api], got %v", tiers[1])
	}

	// Tier 2 should have web
	if !sameElements(tiers[2], []string{"web"}) {
		t.Errorf("expected tier 2 to contain [web], got %v", tiers[2])
	}
}

// Test integration: Circular dependency detection from YAML
func TestIntegration_CircularDependencyFromYAML(t *testing.T) {
	yamlContent := `
version: '3'
services:
  a:
    image: nginx:latest
    depends_on:
      - b
  b:
    image: nginx:latest
    depends_on:
      - a
`
	var config DockerComposeConfig
	err := yaml.Unmarshal([]byte(yamlContent), &config)
	if err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	// Build dependency graph should fail
	_, err = NewDependencyGraph(config.Services)
	if err == nil {
		t.Fatal("expected error for circular dependency, got nil")
	}

	// Check error contains "circular dependency"
	errMsg := err.Error()
	if !containsStr(errMsg, "circular dependency") {
		t.Errorf("expected 'circular dependency' error, got: %v", err)
	}
}

// Test integration: Complex realistic scenario
func TestIntegration_RealisticScenario(t *testing.T) {
	yamlContent := `
version: '3'
services:
  postgres:
    image: postgres:15
  redis:
    image: redis:latest
  rabbitmq:
    image: rabbitmq:latest
  backend:
    image: myapp:backend
    depends_on:
      - postgres
      - redis
      - rabbitmq
  worker:
    image: myapp:worker
    depends_on:
      - postgres
      - rabbitmq
  frontend:
    image: myapp:frontend
    depends_on:
      - backend
  nginx:
    image: nginx:latest
    depends_on:
      - frontend
      - backend
`
	var config DockerComposeConfig
	err := yaml.Unmarshal([]byte(yamlContent), &config)
	if err != nil {
		t.Fatalf("failed to parse YAML: %v", err)
	}

	graph, err := NewDependencyGraph(config.Services)
	if err != nil {
		t.Fatalf("failed to build dependency graph: %v", err)
	}

	tiers := graph.TopologicalSort()

	// Helper to check if slices have same elements
	sameElements := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		found := make(map[string]bool)
		for _, item := range a {
			found[item] = true
		}
		for _, item := range b {
			if !found[item] {
				return false
			}
		}
		return true
	}

	// Verify we have 4 tiers
	if len(tiers) != 4 {
		t.Errorf("expected 4 tiers, got %d", len(tiers))
	}

	// Tier 0: infrastructure services (postgres, redis, rabbitmq)
	if !sameElements(tiers[0], []string{"postgres", "redis", "rabbitmq"}) {
		t.Errorf("expected tier 0 to be infrastructure, got %v", tiers[0])
	}

	// Tier 1: backend and worker (depend on infrastructure)
	if !sameElements(tiers[1], []string{"backend", "worker"}) {
		t.Errorf("expected tier 1 to contain [backend, worker], got %v", tiers[1])
	}

	// Tier 2: frontend (depends on backend)
	if !sameElements(tiers[2], []string{"frontend"}) {
		t.Errorf("expected tier 2 to contain [frontend], got %v", tiers[2])
	}

	// Tier 3: nginx (depends on frontend and backend)
	if !sameElements(tiers[3], []string{"nginx"}) {
		t.Errorf("expected tier 3 to contain [nginx], got %v", tiers[3])
	}
}

// Helper: check if string contains substring
func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

// Helper: simple substring search
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
