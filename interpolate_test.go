package meli

import (
	"strings"
	"testing"
)

// Test helper to create env maps
func makeEnv(pairs ...string) map[string]string {
	env := make(map[string]string)
	for i := 0; i < len(pairs); i += 2 {
		if i+1 < len(pairs) {
			env[pairs[i]] = pairs[i+1]
		}
	}
	return env
}

// ============================================================================
// Category 1: Basic Substitution (10 tests)
// ============================================================================

func TestInterpolateString_SimpleSubstitution(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("${VAR}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "value" {
		t.Errorf("Expected 'value', got '%s'", result)
	}
}

func TestInterpolateString_UndefinedVariable(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${UNDEFINED}", env)
	if err != nil {
		t.Errorf("Unexpected error for undefined variable: %v", err)
	}
	if result != "" {
		t.Errorf("Expected empty string for undefined variable, got '%s'", result)
	}
}

func TestInterpolateString_EmptyVariable(t *testing.T) {
	env := makeEnv("VAR", "")
	result, err := InterpolateString("${VAR}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}
}

func TestInterpolateString_MultipleVariables(t *testing.T) {
	env := makeEnv("VAR1", "hello", "VAR2", "world")
	result, err := InterpolateString("${VAR1} ${VAR2}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "hello world"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_VariableAtStart(t *testing.T) {
	env := makeEnv("VAR", "start")
	result, err := InterpolateString("${VAR} middle end", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "start middle end"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_VariableInMiddle(t *testing.T) {
	env := makeEnv("VAR", "middle")
	result, err := InterpolateString("start ${VAR} end", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "start middle end"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_VariableAtEnd(t *testing.T) {
	env := makeEnv("VAR", "end")
	result, err := InterpolateString("start middle ${VAR}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "start middle end"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_NoVariables(t *testing.T) {
	env := makeEnv()
	input := "plain text with no variables"
	result, err := InterpolateString(input, env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != input {
		t.Errorf("Expected '%s', got '%s'", input, result)
	}
}

func TestInterpolateString_VariableWithUnderscores(t *testing.T) {
	env := makeEnv("MY_VAR_NAME", "value")
	result, err := InterpolateString("${MY_VAR_NAME}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "value" {
		t.Errorf("Expected 'value', got '%s'", result)
	}
}

func TestInterpolateString_VariableWithNumbers(t *testing.T) {
	env := makeEnv("VAR123", "value")
	result, err := InterpolateString("${VAR123}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "value" {
		t.Errorf("Expected 'value', got '%s'", result)
	}
}

// ============================================================================
// Category 2: Operator Tests (18 tests - 3 per operator for 6 operators)
// ============================================================================

// Tests for :- operator (use default if unset OR empty)
func TestInterpolateString_ColonDash_Unset(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR:-default}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "default" {
		t.Errorf("Expected 'default', got '%s'", result)
	}
}

func TestInterpolateString_ColonDash_Empty(t *testing.T) {
	env := makeEnv("VAR", "")
	result, err := InterpolateString("${VAR:-default}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "default" {
		t.Errorf("Expected 'default' for empty var, got '%s'", result)
	}
}

func TestInterpolateString_ColonDash_HasValue(t *testing.T) {
	env := makeEnv("VAR", "actual")
	result, err := InterpolateString("${VAR:-default}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "actual" {
		t.Errorf("Expected 'actual', got '%s'", result)
	}
}

// Tests for - operator (use default only if unset)
func TestInterpolateString_Dash_Unset(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR-default}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "default" {
		t.Errorf("Expected 'default', got '%s'", result)
	}
}

func TestInterpolateString_Dash_Empty(t *testing.T) {
	env := makeEnv("VAR", "")
	result, err := InterpolateString("${VAR-default}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	// Should return empty string, NOT default (different from :-)
	if result != "" {
		t.Errorf("Expected empty string (var is set), got '%s'", result)
	}
}

func TestInterpolateString_Dash_HasValue(t *testing.T) {
	env := makeEnv("VAR", "actual")
	result, err := InterpolateString("${VAR-default}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "actual" {
		t.Errorf("Expected 'actual', got '%s'", result)
	}
}

// Tests for :? operator (error if unset OR empty)
func TestInterpolateString_ColonQuestion_Unset(t *testing.T) {
	env := makeEnv()
	_, err := InterpolateString("${VAR:?VAR is required}", env)
	if err == nil {
		t.Error("Expected error for unset variable with :? operator")
	}
	if !strings.Contains(err.Error(), "VAR is required") {
		t.Errorf("Expected error message 'VAR is required', got '%s'", err.Error())
	}
}

func TestInterpolateString_ColonQuestion_Empty(t *testing.T) {
	env := makeEnv("VAR", "")
	_, err := InterpolateString("${VAR:?VAR is required}", env)
	if err == nil {
		t.Error("Expected error for empty variable with :? operator")
	}
}

func TestInterpolateString_ColonQuestion_HasValue(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("${VAR:?error}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "value" {
		t.Errorf("Expected 'value', got '%s'", result)
	}
}

func TestInterpolateString_ColonQuestion_DefaultMessage(t *testing.T) {
	env := makeEnv()
	_, err := InterpolateString("${VAR:?}", env)
	if err == nil {
		t.Error("Expected error for unset variable with :? operator")
	}
	if !strings.Contains(err.Error(), "VAR") && !strings.Contains(err.Error(), "required") {
		t.Errorf("Expected default error message about VAR, got '%s'", err.Error())
	}
}

// Tests for ? operator (error only if unset)
func TestInterpolateString_Question_Unset(t *testing.T) {
	env := makeEnv()
	_, err := InterpolateString("${VAR?VAR is required}", env)
	if err == nil {
		t.Error("Expected error for unset variable with ? operator")
	}
}

func TestInterpolateString_Question_Empty(t *testing.T) {
	env := makeEnv("VAR", "")
	result, err := InterpolateString("${VAR?error}", env)
	if err != nil {
		t.Errorf("Unexpected error for empty (but set) variable: %v", err)
	}
	// Should return empty string without error
	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}
}

func TestInterpolateString_Question_HasValue(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("${VAR?error}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "value" {
		t.Errorf("Expected 'value', got '%s'", result)
	}
}

// Tests for :+ operator (use replacement if set and non-empty)
func TestInterpolateString_ColonPlus_Unset(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR:+replacement}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("Expected empty string for unset var, got '%s'", result)
	}
}

func TestInterpolateString_ColonPlus_Empty(t *testing.T) {
	env := makeEnv("VAR", "")
	result, err := InterpolateString("${VAR:+replacement}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("Expected empty string for empty var, got '%s'", result)
	}
}

func TestInterpolateString_ColonPlus_HasValue(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("${VAR:+replacement}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "replacement" {
		t.Errorf("Expected 'replacement', got '%s'", result)
	}
}

// Tests for + operator (use replacement if set, even if empty)
func TestInterpolateString_Plus_Unset(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR+replacement}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("Expected empty string for unset var, got '%s'", result)
	}
}

func TestInterpolateString_Plus_Empty(t *testing.T) {
	env := makeEnv("VAR", "")
	result, err := InterpolateString("${VAR+replacement}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	// Should use replacement since var is set (even though empty)
	if result != "replacement" {
		t.Errorf("Expected 'replacement' (var is set), got '%s'", result)
	}
}

func TestInterpolateString_Plus_HasValue(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("${VAR+replacement}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "replacement" {
		t.Errorf("Expected 'replacement', got '%s'", result)
	}
}

// ============================================================================
// Category 3: Nested Expansion (5 tests)
// ============================================================================

func TestInterpolateString_NestedTwoLevels(t *testing.T) {
	env := makeEnv("B", "fallback")
	result, err := InterpolateString("${A:-${B:-default}}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "fallback" {
		t.Errorf("Expected 'fallback', got '%s'", result)
	}
}

func TestInterpolateString_NestedTwoLevelsAllDefined(t *testing.T) {
	env := makeEnv("A", "first", "B", "second")
	result, err := InterpolateString("${A:-${B:-default}}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "first" {
		t.Errorf("Expected 'first', got '%s'", result)
	}
}

func TestInterpolateString_NestedAllUndefined(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${A:-${B:-ultimate_default}}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "ultimate_default" {
		t.Errorf("Expected 'ultimate_default', got '%s'", result)
	}
}

func TestInterpolateString_NestedDifferentOperators(t *testing.T) {
	env := makeEnv("B", "")
	result, err := InterpolateString("${A:-${B:+used_if_B_set}}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	// A is unset, so use default
	// B is empty, so :+ returns empty
	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}
}

func TestInterpolateString_NestedWithPlainText(t *testing.T) {
	env := makeEnv("B", "inner")
	result, err := InterpolateString("prefix_${A:-${B}_suffix}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "prefix_inner_suffix"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// ============================================================================
// Category 4: Escaping (5 tests)
// ============================================================================

func TestInterpolateString_EscapedDollar(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("$$VAR", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "$VAR" {
		t.Errorf("Expected '$VAR', got '%s'", result)
	}
}

func TestInterpolateString_EscapedDollarWithBraces(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("$${VAR}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "${VAR}" {
		t.Errorf("Expected '${VAR}', got '%s'", result)
	}
}

func TestInterpolateString_MixedEscapedAndReal(t *testing.T) {
	env := makeEnv("REAL", "value")
	result, err := InterpolateString("$$FAKE ${REAL}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "$FAKE value"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_MultipleEscapedDollars(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("$$A $$B $$C", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "$A $B $C"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_EscapedInCommand(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("echo $$PATH:${VAR}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "echo $PATH:value"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// ============================================================================
// Category 5: Edge Cases (7 tests)
// ============================================================================

func TestInterpolateString_EmptyInput(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}
}

func TestInterpolateString_OnlyDollarSign(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("$", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if result != "$" {
		t.Errorf("Expected '$', got '%s'", result)
	}
}

func TestInterpolateString_MalformedNoClosingBrace(t *testing.T) {
	env := makeEnv("VAR", "value")
	result, err := InterpolateString("${VAR", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	// Should return as-is if malformed
	if result != "${VAR" {
		t.Errorf("Expected '${VAR', got '%s'", result)
	}
}

func TestInterpolateString_SpecialCharsInDefault(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR:-special!@#chars}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "special!@#chars"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_ColonInDefault(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR:-http://example.com:8080}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "http://example.com:8080"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_SpacesInDefault(t *testing.T) {
	env := makeEnv()
	result, err := InterpolateString("${VAR:-default with spaces}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "default with spaces"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_EmptyEnvMap(t *testing.T) {
	result, err := InterpolateString("${VAR:-default}", nil)
	if err != nil {
		t.Errorf("Unexpected error with nil env: %v", err)
	}
	if result != "default" {
		t.Errorf("Expected 'default', got '%s'", result)
	}
}

// ============================================================================
// Category 6: Complex Real-World Scenarios (5 tests)
// ============================================================================

func TestInterpolateString_ComposeImageTag(t *testing.T) {
	env := makeEnv("IMAGE_NAME", "nginx", "TAG", "1.21")
	result, err := InterpolateString("${IMAGE_NAME}:${TAG}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "nginx:1.21"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_ComposePortMapping(t *testing.T) {
	env := makeEnv("HOST_PORT", "8080")
	result, err := InterpolateString("${HOST_PORT:-3000}:3000", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "8080:3000"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_ComposeEnvValue(t *testing.T) {
	env := makeEnv("ENV", "production", "DEBUG", "")
	result, err := InterpolateString("API_URL=${API_URL:-https://api.example.com} DEBUG=${DEBUG:-false}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "API_URL=https://api.example.com DEBUG=false"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_ComposeCommand(t *testing.T) {
	env := makeEnv("CMD", "serve")
	result, err := InterpolateString("/app/bin/server ${CMD:-start} --port ${PORT:-8080}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "/app/bin/server serve --port 8080"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolateString_ComposeVolumePath(t *testing.T) {
	env := makeEnv("DATA_DIR", "/var/data")
	result, err := InterpolateString("${DATA_DIR:-./data}:/app/data:ro", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	expected := "/var/data:/app/data:ro"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

// ============================================================================
// Integration Tests - End-to-end YAML processing
// ============================================================================

func TestInterpolation_EndToEndYAML(t *testing.T) {
	// Simulate full YAML with variables
	yamlContent := `
version: '3'
services:
  web:
    image: ${IMAGE_NAME:-nginx}:${TAG:-latest}
    ports:
      - "${HOST_PORT:-8080}:80"
    environment:
      - DEBUG=${DEBUG:-false}
`
	env := makeEnv(
		"IMAGE_NAME", "alpine",
		"HOST_PORT", "9000",
		"DEBUG", "true",
	)

	result, err := InterpolateString(yamlContent, env)
	if err != nil {
		t.Errorf("Unexpected error in YAML interpolation: %v", err)
	}

	// Check that variables were replaced
	if !strings.Contains(result, "alpine:latest") {
		t.Error("Expected 'alpine:latest' in result")
	}
	if !strings.Contains(result, "9000:80") {
		t.Error("Expected '9000:80' in result")
	}
	if !strings.Contains(result, "DEBUG=true") {
		t.Error("Expected 'DEBUG=true' in result")
	}
	// Original ${...} patterns should be gone
	if strings.Contains(result, "${IMAGE_NAME}") || strings.Contains(result, "${HOST_PORT}") {
		t.Error("Variables not fully interpolated")
	}
}

func TestInterpolation_YAMLEscapedDollar(t *testing.T) {
	yamlContent := `
services:
  web:
    command: "echo $$PATH && echo ${VAR}"
`
	env := makeEnv("VAR", "value")

	result, err := InterpolateString(yamlContent, env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// $$ should become $, ${VAR} should become value
	if !strings.Contains(result, "echo $PATH") {
		t.Error("Expected escaped $$ to become single $")
	}
	if !strings.Contains(result, "echo value") {
		t.Error("Expected ${VAR} to be replaced with 'value'")
	}
}

func TestInterpolation_YAMLErrorOnRequiredVar(t *testing.T) {
	yamlContent := `
services:
  web:
    environment:
      - REQUIRED=${REQUIRED_VAR:?REQUIRED_VAR must be set}
`
	env := makeEnv() // Empty - missing REQUIRED_VAR

	_, err := InterpolateString(yamlContent, env)
	if err == nil {
		t.Error("Expected error for missing required variable")
	}
	if !strings.Contains(err.Error(), "REQUIRED_VAR must be set") {
		t.Errorf("Expected error message about REQUIRED_VAR, got: %s", err.Error())
	}
}

func TestInterpolation_PrecedenceShellOverEnvFile(t *testing.T) {
	// Simulate shell environment overriding .env file
	env := makeEnv(
		"VAR", "from_shell", // Shell value should win
	)

	result, err := InterpolateString("Value: ${VAR}", env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	expected := "Value: from_shell"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestInterpolation_MultipleServicesWithDefaults(t *testing.T) {
	yamlContent := `
services:
  web:
    image: ${WEB_IMAGE:-nginx}
  db:
    image: ${DB_IMAGE:-postgres}
  cache:
    image: ${CACHE_IMAGE:-redis}
`
	// Only provide one of the three
	env := makeEnv("DB_IMAGE", "mysql")

	result, err := InterpolateString(yamlContent, env)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Check defaults were used
	if !strings.Contains(result, "nginx") {
		t.Error("Expected default 'nginx' for WEB_IMAGE")
	}
	if !strings.Contains(result, "mysql") {
		t.Error("Expected 'mysql' from env for DB_IMAGE")
	}
	if !strings.Contains(result, "redis") {
		t.Error("Expected default 'redis' for CACHE_IMAGE")
	}
}
