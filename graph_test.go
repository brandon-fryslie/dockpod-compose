package meli

import (
	"fmt"
	"strings"
	"testing"
)

// Helper function to check if a slice contains a string
func contains(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}

// Helper function to check if two string slices contain the same elements (order-independent)
func sameElements(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, item := range a {
		if !contains(b, item) {
			return false
		}
	}
	return true
}

// Test 1: NewDependencyGraph builds adjacency list correctly
func TestNewDependencyGraph_BuildsAdjacencyList(t *testing.T) {
	services := map[string]ComposeService{
		"db": {Image: "postgres:15"},
		"api": {Image: "nginx:latest", DependsOn: []string{"db"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(graph.allServices) != 2 {
		t.Errorf("expected 2 services, got %d", len(graph.allServices))
	}

	if !sameElements(graph.adjacencyList["api"], []string{"db"}) {
		t.Errorf("expected api to depend on [db], got %v", graph.adjacencyList["api"])
	}

	if len(graph.adjacencyList["db"]) != 0 {
		t.Errorf("expected db to have no dependencies, got %v", graph.adjacencyList["db"])
	}
}

// Test 2: All services are added to graph, even with no dependencies
func TestNewDependencyGraph_AllServicesAdded(t *testing.T) {
	services := map[string]ComposeService{
		"service1": {Image: "nginx:latest"},
		"service2": {Image: "redis:latest"},
		"service3": {Image: "postgres:15"},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(graph.allServices) != 3 {
		t.Errorf("expected 3 services, got %d", len(graph.allServices))
	}

	for serviceName := range services {
		if !contains(graph.allServices, serviceName) {
			t.Errorf("service %q not found in graph.allServices", serviceName)
		}
	}
}

// Test 3: Service names validated - dependency must exist
func TestNewDependencyGraph_NonExistentDependency(t *testing.T) {
	services := map[string]ComposeService{
		"api": {Image: "nginx:latest", DependsOn: []string{"nonexistent"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for non-existent dependency, got nil")
	}

	expectedMsg := "depends on non-existent service"
	if !strings.Contains(err.Error(), expectedMsg) {
		t.Errorf("expected error to contain %q, got %q", expectedMsg, err.Error())
	}
}

// Test 4: Self-cycle detected with error message
func TestValidateNoCycles_SelfCycle(t *testing.T) {
	services := map[string]ComposeService{
		"api": {Image: "nginx:latest", DependsOn: []string{"api"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for self-cycle, got nil")
	}

	expectedMsg := "circular dependency: api depends on itself"
	if err.Error() != expectedMsg {
		t.Errorf("expected error %q, got %q", expectedMsg, err.Error())
	}
}

// Test 5: Two-service cycle detected with path
func TestValidateNoCycles_TwoCycle(t *testing.T) {
	services := map[string]ComposeService{
		"a": {Image: "nginx:latest", DependsOn: []string{"b"}},
		"b": {Image: "nginx:latest", DependsOn: []string{"a"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for two-cycle, got nil")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, "circular dependency") {
		t.Errorf("expected error to contain 'circular dependency', got %q", errMsg)
	}

	// Check that the cycle path is present (a → b → a or b → a → b)
	if !(strings.Contains(errMsg, "a → b → a") || strings.Contains(errMsg, "b → a → b")) {
		t.Errorf("expected cycle path in error, got %q", errMsg)
	}
}

// Test 6: Three-service cycle detected with path
func TestValidateNoCycles_ThreeCycle(t *testing.T) {
	services := map[string]ComposeService{
		"a": {Image: "nginx:latest", DependsOn: []string{"b"}},
		"b": {Image: "nginx:latest", DependsOn: []string{"c"}},
		"c": {Image: "nginx:latest", DependsOn: []string{"a"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for three-cycle, got nil")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, "circular dependency") {
		t.Errorf("expected error to contain 'circular dependency', got %q", errMsg)
	}

	// Check for cycle path presence
	hasValidCyclePath := strings.Contains(errMsg, "a → b → c → a") ||
		strings.Contains(errMsg, "b → c → a → b") ||
		strings.Contains(errMsg, "c → a → b → c")

	if !hasValidCyclePath {
		t.Errorf("expected cycle path in error, got %q", errMsg)
	}
}

// Test 7: No cycle with valid dependencies
func TestValidateNoCycles_ValidGraph(t *testing.T) {
	services := map[string]ComposeService{
		"db":    {Image: "postgres:15"},
		"cache": {Image: "redis:latest"},
		"api":   {Image: "nginx:latest", DependsOn: []string{"db", "cache"}},
		"web":   {Image: "nginx:latest", DependsOn: []string{"api"}},
	}

	_, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error for valid graph, got %v", err)
	}
}

// Test 8: TopologicalSort returns correct tier structure
func TestTopologicalSort_SimpleDependency(t *testing.T) {
	services := map[string]ComposeService{
		"db":  {Image: "postgres:15"},
		"api": {Image: "nginx:latest", DependsOn: []string{"db"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(tiers))
	}

	// Tier 0 should contain db
	if !contains(tiers[0], "db") {
		t.Errorf("expected tier 0 to contain db, got %v", tiers[0])
	}

	// Tier 1 should contain api
	if !contains(tiers[1], "api") {
		t.Errorf("expected tier 1 to contain api, got %v", tiers[1])
	}
}

// Test 9: Tier 0 contains services with no dependencies
func TestTopologicalSort_Tier0NoDependencies(t *testing.T) {
	services := map[string]ComposeService{
		"db":    {Image: "postgres:15"},
		"cache": {Image: "redis:latest"},
		"api":   {Image: "nginx:latest", DependsOn: []string{"db", "cache"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	// Tier 0 should contain db and cache (no dependencies)
	if !sameElements(tiers[0], []string{"db", "cache"}) {
		t.Errorf("expected tier 0 to contain [db, cache], got %v", tiers[0])
	}
}

// Test 10: Services in same tier are independent (parallel safe)
func TestTopologicalSort_SameTierIndependent(t *testing.T) {
	services := map[string]ComposeService{
		"db":      {Image: "postgres:15"},
		"service1": {Image: "nginx:latest", DependsOn: []string{"db"}},
		"service2": {Image: "nginx:latest", DependsOn: []string{"db"}},
		"service3": {Image: "nginx:latest", DependsOn: []string{"db"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(tiers))
	}

	// Tier 1 should contain all three services (they only depend on db, not each other)
	if !sameElements(tiers[1], []string{"service1", "service2", "service3"}) {
		t.Errorf("expected tier 1 to contain [service1, service2, service3], got %v", tiers[1])
	}
}

// Test 11: Complex multi-tier graph
func TestTopologicalSort_ComplexGraph(t *testing.T) {
	services := map[string]ComposeService{
		"db":    {Image: "postgres:15"},
		"cache": {Image: "redis:latest"},
		"api":   {Image: "nginx:latest", DependsOn: []string{"db", "cache"}},
		"web":   {Image: "nginx:latest", DependsOn: []string{"api"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 3 {
		t.Errorf("expected 3 tiers, got %d", len(tiers))
	}

	// Tier 0: db, cache
	if !sameElements(tiers[0], []string{"db", "cache"}) {
		t.Errorf("expected tier 0 to contain [db, cache], got %v", tiers[0])
	}

	// Tier 1: api
	if !sameElements(tiers[1], []string{"api"}) {
		t.Errorf("expected tier 1 to contain [api], got %v", tiers[1])
	}

	// Tier 2: web
	if !sameElements(tiers[2], []string{"web"}) {
		t.Errorf("expected tier 2 to contain [web], got %v", tiers[2])
	}
}

// Test 12: Empty service map
func TestNewDependencyGraph_EmptyServices(t *testing.T) {
	services := map[string]ComposeService{}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(graph.allServices) != 0 {
		t.Errorf("expected 0 services, got %d", len(graph.allServices))
	}

	tiers := graph.TopologicalSort()
	if len(tiers) != 0 {
		t.Errorf("expected 0 tiers, got %d", len(tiers))
	}
}

// Test 13: Single service with no dependencies
func TestNewDependencyGraph_SingleService(t *testing.T) {
	services := map[string]ComposeService{
		"api": {Image: "nginx:latest"},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 1 {
		t.Errorf("expected 1 tier, got %d", len(tiers))
	}

	if !contains(tiers[0], "api") {
		t.Errorf("expected tier 0 to contain api, got %v", tiers[0])
	}
}

// Test 14: Multiple independent services
func TestTopologicalSort_MultipleIndependentServices(t *testing.T) {
	services := map[string]ComposeService{
		"service1": {Image: "nginx:latest"},
		"service2": {Image: "redis:latest"},
		"service3": {Image: "postgres:15"},
		"service4": {Image: "mongo:latest"},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 1 {
		t.Errorf("expected 1 tier, got %d", len(tiers))
	}

	// All services should be in tier 0 (no dependencies)
	if !sameElements(tiers[0], []string{"service1", "service2", "service3", "service4"}) {
		t.Errorf("expected tier 0 to contain all services, got %v", tiers[0])
	}
}

// Test 15: Diamond dependency pattern
func TestTopologicalSort_DiamondDependency(t *testing.T) {
	services := map[string]ComposeService{
		"db":       {Image: "postgres:15"},
		"service1": {Image: "nginx:latest", DependsOn: []string{"db"}},
		"service2": {Image: "redis:latest", DependsOn: []string{"db"}},
		"api":      {Image: "nginx:latest", DependsOn: []string{"service1", "service2"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 3 {
		t.Errorf("expected 3 tiers, got %d", len(tiers))
	}

	// Tier 0: db
	if !sameElements(tiers[0], []string{"db"}) {
		t.Errorf("expected tier 0 to contain [db], got %v", tiers[0])
	}

	// Tier 1: service1, service2
	if !sameElements(tiers[1], []string{"service1", "service2"}) {
		t.Errorf("expected tier 1 to contain [service1, service2], got %v", tiers[1])
	}

	// Tier 2: api
	if !sameElements(tiers[2], []string{"api"}) {
		t.Errorf("expected tier 2 to contain [api], got %v", tiers[2])
	}
}

// Test 16: Service with multiple dependencies
func TestTopologicalSort_MultipleDependencies(t *testing.T) {
	services := map[string]ComposeService{
		"db":    {Image: "postgres:15"},
		"cache": {Image: "redis:latest"},
		"queue": {Image: "rabbitmq:latest"},
		"api":   {Image: "nginx:latest", DependsOn: []string{"db", "cache", "queue"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(tiers))
	}

	// Tier 0: db, cache, queue
	if !sameElements(tiers[0], []string{"db", "cache", "queue"}) {
		t.Errorf("expected tier 0 to contain [db, cache, queue], got %v", tiers[0])
	}

	// Tier 1: api
	if !sameElements(tiers[1], []string{"api"}) {
		t.Errorf("expected tier 1 to contain [api], got %v", tiers[1])
	}
}

// Test 17: Long dependency chain
func TestTopologicalSort_LongChain(t *testing.T) {
	services := map[string]ComposeService{
		"s1": {Image: "nginx:latest"},
		"s2": {Image: "nginx:latest", DependsOn: []string{"s1"}},
		"s3": {Image: "nginx:latest", DependsOn: []string{"s2"}},
		"s4": {Image: "nginx:latest", DependsOn: []string{"s3"}},
		"s5": {Image: "nginx:latest", DependsOn: []string{"s4"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 5 {
		t.Errorf("expected 5 tiers, got %d", len(tiers))
	}

	// Each tier should contain exactly one service in order
	for i := 0; i < 5; i++ {
		expectedService := fmt.Sprintf("s%d", i+1)
		if !contains(tiers[i], expectedService) {
			t.Errorf("expected tier %d to contain %s, got %v", i, expectedService, tiers[i])
		}
	}
}

// Test 18: Multiple non-existent dependencies
func TestNewDependencyGraph_MultipleNonExistentDeps(t *testing.T) {
	services := map[string]ComposeService{
		"api": {Image: "nginx:latest", DependsOn: []string{"nonexistent1", "nonexistent2"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for non-existent dependencies, got nil")
	}

	// Should report the first non-existent dependency
	if !strings.Contains(err.Error(), "depends on non-existent service") {
		t.Errorf("expected error about non-existent service, got %q", err.Error())
	}
}

// Test 19: Cycle in subset of graph
func TestValidateNoCycles_CycleInSubset(t *testing.T) {
	services := map[string]ComposeService{
		"db": {Image: "postgres:15"},
		"a":  {Image: "nginx:latest", DependsOn: []string{"b"}},
		"b":  {Image: "nginx:latest", DependsOn: []string{"c"}},
		"c":  {Image: "nginx:latest", DependsOn: []string{"a"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for cycle, got nil")
	}

	if !strings.Contains(err.Error(), "circular dependency") {
		t.Errorf("expected circular dependency error, got %q", err.Error())
	}
}

// Test 20: Empty dependencies slice vs nil
func TestNewDependencyGraph_EmptyVsNilDependencies(t *testing.T) {
	services := map[string]ComposeService{
		"service1": {Image: "nginx:latest", DependsOn: []string{}},
		"service2": {Image: "nginx:latest", DependsOn: nil},
		"service3": {Image: "nginx:latest"},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// All services should be in tier 0 (no dependencies)
	tiers := graph.TopologicalSort()
	if len(tiers) != 1 {
		t.Errorf("expected 1 tier, got %d", len(tiers))
	}
}

// Test 21: Case sensitivity in service names
func TestNewDependencyGraph_CaseSensitivity(t *testing.T) {
	services := map[string]ComposeService{
		"DB": {Image: "postgres:15"},
		"api": {Image: "nginx:latest", DependsOn: []string{"db"}}, // lowercase "db"
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for case-sensitive service name mismatch, got nil")
	}

	if !strings.Contains(err.Error(), "depends on non-existent service") {
		t.Errorf("expected non-existent service error, got %q", err.Error())
	}
}

// Test 22: Wide graph (many services at same level)
func TestTopologicalSort_WideGraph(t *testing.T) {
	services := map[string]ComposeService{
		"base": {Image: "nginx:latest"},
	}

	// Add 10 services that all depend on "base"
	for i := 1; i <= 10; i++ {
		services[fmt.Sprintf("service%d", i)] = ComposeService{
			Image:     "nginx:latest",
			DependsOn: []string{"base"},
		}
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(tiers))
	}

	// Tier 0 should contain only "base"
	if len(tiers[0]) != 1 || !contains(tiers[0], "base") {
		t.Errorf("expected tier 0 to contain only [base], got %v", tiers[0])
	}

	// Tier 1 should contain all 10 services
	if len(tiers[1]) != 10 {
		t.Errorf("expected tier 1 to contain 10 services, got %d", len(tiers[1]))
	}
}

// Test 23: Complex realistic scenario
func TestTopologicalSort_RealisticScenario(t *testing.T) {
	services := map[string]ComposeService{
		"postgres":   {Image: "postgres:15"},
		"redis":      {Image: "redis:latest"},
		"rabbitmq":   {Image: "rabbitmq:latest"},
		"backend":    {Image: "myapp:backend", DependsOn: []string{"postgres", "redis", "rabbitmq"}},
		"worker":     {Image: "myapp:worker", DependsOn: []string{"postgres", "rabbitmq"}},
		"frontend":   {Image: "myapp:frontend", DependsOn: []string{"backend"}},
		"nginx":      {Image: "nginx:latest", DependsOn: []string{"frontend", "backend"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	// Verify tier 0 contains only infrastructure services
	if !sameElements(tiers[0], []string{"postgres", "redis", "rabbitmq"}) {
		t.Errorf("expected tier 0 to contain infrastructure, got %v", tiers[0])
	}

	// Verify backend and worker are in tier 1
	if !sameElements(tiers[1], []string{"backend", "worker"}) {
		t.Errorf("expected tier 1 to contain [backend, worker], got %v", tiers[1])
	}

	// Verify frontend is in tier 2
	if !sameElements(tiers[2], []string{"frontend"}) {
		t.Errorf("expected tier 2 to contain [frontend], got %v", tiers[2])
	}

	// Verify nginx is in tier 3
	if !sameElements(tiers[3], []string{"nginx"}) {
		t.Errorf("expected tier 3 to contain [nginx], got %v", tiers[3])
	}
}

// Test 24: Graph with isolated components
func TestTopologicalSort_IsolatedComponents(t *testing.T) {
	services := map[string]ComposeService{
		"db1":  {Image: "postgres:15"},
		"app1": {Image: "nginx:latest", DependsOn: []string{"db1"}},
		"db2":  {Image: "mysql:latest"},
		"app2": {Image: "nginx:latest", DependsOn: []string{"db2"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tiers := graph.TopologicalSort()

	if len(tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(tiers))
	}

	// Tier 0: both databases
	if !sameElements(tiers[0], []string{"db1", "db2"}) {
		t.Errorf("expected tier 0 to contain [db1, db2], got %v", tiers[0])
	}

	// Tier 1: both apps
	if !sameElements(tiers[1], []string{"app1", "app2"}) {
		t.Errorf("expected tier 1 to contain [app1, app2], got %v", tiers[1])
	}
}

// Test 25: Duplicate dependencies in DependsOn list
func TestNewDependencyGraph_DuplicateDependencies(t *testing.T) {
	services := map[string]ComposeService{
		"db":  {Image: "postgres:15"},
		"api": {Image: "nginx:latest", DependsOn: []string{"db", "db", "db"}},
	}

	graph, err := NewDependencyGraph(services)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should handle duplicates gracefully
	tiers := graph.TopologicalSort()
	if len(tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(tiers))
	}
}

// Test 26: Four-service cycle
func TestValidateNoCycles_FourCycle(t *testing.T) {
	services := map[string]ComposeService{
		"a": {Image: "nginx:latest", DependsOn: []string{"b"}},
		"b": {Image: "nginx:latest", DependsOn: []string{"c"}},
		"c": {Image: "nginx:latest", DependsOn: []string{"d"}},
		"d": {Image: "nginx:latest", DependsOn: []string{"a"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for four-cycle, got nil")
	}

	if !strings.Contains(err.Error(), "circular dependency") {
		t.Errorf("expected circular dependency error, got %q", err.Error())
	}
}

// Test 27: Service depending on itself indirectly
func TestValidateNoCycles_IndirectSelfDependency(t *testing.T) {
	services := map[string]ComposeService{
		"a": {Image: "nginx:latest", DependsOn: []string{"b"}},
		"b": {Image: "nginx:latest", DependsOn: []string{"c"}},
		"c": {Image: "nginx:latest", DependsOn: []string{"a"}},
	}

	_, err := NewDependencyGraph(services)
	if err == nil {
		t.Fatal("expected error for indirect self-dependency, got nil")
	}

	if !strings.Contains(err.Error(), "circular dependency") {
		t.Errorf("expected circular dependency error, got %q", err.Error())
	}
}
