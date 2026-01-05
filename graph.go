package meli

import (
	"fmt"
	"strings"
)

// DependencyGraph represents a directed graph of service dependencies
type DependencyGraph struct {
	// adjacencyList maps each service to its dependencies
	adjacencyList map[string][]string
	// allServices contains all service names
	allServices []string
}

// NewDependencyGraph builds a dependency graph from services and validates it
func NewDependencyGraph(services map[string]ComposeService) (*DependencyGraph, error) {
	graph := &DependencyGraph{
		adjacencyList: make(map[string][]string),
		allServices:   make([]string, 0, len(services)),
	}

	// Build adjacency list and collect all service names
	for serviceName, service := range services {
		graph.allServices = append(graph.allServices, serviceName)
		graph.adjacencyList[serviceName] = service.DependsOn
	}

	// Validate that all dependencies exist
	for serviceName, deps := range graph.adjacencyList {
		for _, dep := range deps {
			if _, exists := services[dep]; !exists {
				return nil, fmt.Errorf("service %q depends on non-existent service %q", serviceName, dep)
			}
		}
	}

	// Validate no cycles exist
	if err := graph.ValidateNoCycles(); err != nil {
		return nil, err
	}

	return graph, nil
}

// ValidateNoCycles performs DFS-based cycle detection with path tracking
func (g *DependencyGraph) ValidateNoCycles() error {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	path := []string{}

	var dfs func(string) error
	dfs = func(node string) error {
		visited[node] = true
		recStack[node] = true
		path = append(path, node)

		for _, neighbor := range g.adjacencyList[node] {
			// Self-cycle check
			if neighbor == node {
				return fmt.Errorf("circular dependency: %s depends on itself", node)
			}

			if !visited[neighbor] {
				if err := dfs(neighbor); err != nil {
					return err
				}
			} else if recStack[neighbor] {
				// Found a cycle - build the cycle path
				cyclePath := []string{}
				foundStart := false
				for _, p := range path {
					if p == neighbor {
						foundStart = true
					}
					if foundStart {
						cyclePath = append(cyclePath, p)
					}
				}
				cyclePath = append(cyclePath, neighbor)
				return fmt.Errorf("circular dependency: %s", strings.Join(cyclePath, " → "))
			}
		}

		recStack[node] = false
		path = path[:len(path)-1]
		return nil
	}

	for _, service := range g.allServices {
		if !visited[service] {
			if err := dfs(service); err != nil {
				return err
			}
		}
	}

	return nil
}

// TopologicalSort returns services grouped by tier using Kahn's algorithm
// Tier 0 contains services with no dependencies
// Services in the same tier can be started in parallel
func (g *DependencyGraph) TopologicalSort() [][]string {
	// Calculate in-degree for each service (number of dependencies)
	// In-degree = number of services that this service depends on
	inDegree := make(map[string]int)
	for _, service := range g.allServices {
		inDegree[service] = len(g.adjacencyList[service])
	}

	// Find all services with in-degree 0 (no dependencies)
	tiers := [][]string{}
	currentTier := []string{}
	for service, degree := range inDegree {
		if degree == 0 {
			currentTier = append(currentTier, service)
		}
	}

	// Process tiers
	processed := make(map[string]bool)
	for len(currentTier) > 0 {
		tiers = append(tiers, currentTier)

		// Mark current tier as processed BEFORE checking for next tier
		for _, service := range currentTier {
			processed[service] = true
		}

		// Build next tier - services whose dependencies are all processed
		nextTier := []string{}
		for _, service := range g.allServices {
			if processed[service] {
				continue
			}

			allDepsProcessed := true
			for _, dep := range g.adjacencyList[service] {
				if !processed[dep] {
					allDepsProcessed = false
					break
				}
			}

			if allDepsProcessed {
				nextTier = append(nextTier, service)
			}
		}

		currentTier = nextTier
	}

	return tiers
}
