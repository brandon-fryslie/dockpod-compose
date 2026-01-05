package meli

import (
	"fmt"
	"log/slog"
	"strings"
)

const (
	// maxExpansionDepth prevents infinite recursion in nested variable expansion
	maxExpansionDepth = 2
)

// InterpolateString expands variable references in the input string according to
// Docker Compose specification syntax. It supports all standard operators:
//   - ${VAR}         - Simple substitution (warns if undefined)
//   - ${VAR:-word}   - Use word if VAR is unset or empty
//   - ${VAR-word}    - Use word only if VAR is unset
//   - ${VAR:?error}  - Error if VAR is unset or empty
//   - ${VAR?error}   - Error only if VAR is unset
//   - ${VAR:+word}   - Use word if VAR is set (ignore if unset/empty)
//   - $$             - Escape to literal $
//
// Nested expansion is supported up to maxExpansionDepth levels.
// Variable precedence: env map parameter > nothing (with warning)
func InterpolateString(input string, env map[string]string) (string, error) {
	return interpolateStringWithDepth(input, env, 0)
}

// interpolateStringWithDepth is the internal recursive implementation that tracks depth
func interpolateStringWithDepth(input string, env map[string]string, depth int) (string, error) {
	if depth > maxExpansionDepth {
		return input, fmt.Errorf("variable expansion exceeded maximum depth of %d", maxExpansionDepth)
	}

	var result strings.Builder
	i := 0

	for i < len(input) {
		// Check for escaped dollar sign
		if i < len(input)-1 && input[i] == '$' && input[i+1] == '$' {
			result.WriteByte('$')
			i += 2
			continue
		}

		// Check for variable substitution
		if i < len(input)-1 && input[i] == '$' && input[i+1] == '{' {
			// Find the matching closing brace (handling nested braces)
			closeIdx, operatorIdx, operator, err := findClosingBrace(input, i+2)
			if err != nil {
				// Malformed, write as-is and continue
				result.WriteByte(input[i])
				i++
				continue
			}

			// Extract variable name
			varEndIdx := operatorIdx
			if varEndIdx == -1 {
				varEndIdx = closeIdx
			}
			varName := input[i+2 : varEndIdx]

			// Validate variable name (uppercase letters, numbers, underscores only)
			if !isValidVarName(varName) {
				// Invalid variable name, write as-is
				result.WriteString(input[i : closeIdx+1])
				i = closeIdx + 1
				continue
			}

			// Extract operand (everything after operator, if present)
			operand := ""
			if operatorIdx != -1 {
				operandStart := operatorIdx + len(operator)
				operand = input[operandStart:closeIdx]
			}

			// Expand the variable
			expanded, expandErr := expandVariable(varName, operator, operand, env, depth)
			if expandErr != nil {
				return "", expandErr
			}

			result.WriteString(expanded)
			i = closeIdx + 1
			continue
		}

		// Regular character
		result.WriteByte(input[i])
		i++
	}

	return result.String(), nil
}

// findClosingBrace finds the matching closing brace and the operator position
// Returns: closeIdx, operatorIdx, operator, error
func findClosingBrace(input string, start int) (int, int, string, error) {
	braceDepth := 1
	operatorIdx := -1
	operator := ""
	i := start

	// First, find the variable name end (letters, numbers, underscores)
	varEnd := i
	for varEnd < len(input) && (isVarChar(input[varEnd])) {
		varEnd++
	}

	// Check for operator after variable name
	if varEnd < len(input) {
		op, opLen := detectOperator(input[varEnd:])
		if op != "" {
			operatorIdx = varEnd
			operator = op
			i = varEnd + opLen
		} else {
			i = varEnd
		}
	}

	// Now find the closing brace, counting nested braces
	for i < len(input) {
		if input[i] == '{' {
			braceDepth++
		} else if input[i] == '}' {
			braceDepth--
			if braceDepth == 0 {
				return i, operatorIdx, operator, nil
			}
		}
		i++
	}

	return -1, -1, "", fmt.Errorf("unmatched opening brace")
}

// detectOperator checks if the string starts with a valid operator
// Returns the operator and its length
func detectOperator(s string) (string, int) {
	operators := []string{":-", ":=", ":?", ":+", "-", "=", "?", "+"}
	for _, op := range operators {
		if strings.HasPrefix(s, op) {
			return op, len(op)
		}
	}
	return "", 0
}

// isVarChar returns true if the character is valid in a variable name
func isVarChar(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

// isValidVarName returns true if the string is a valid variable name
func isValidVarName(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isVarChar(s[i]) {
			return false
		}
	}
	return true
}

// expandVariable expands a single variable reference
func expandVariable(varName, operator, operand string, env map[string]string, depth int) (string, error) {
	// Get the variable value
	value, exists := env[varName]
	isEmpty := value == ""

	// Process based on operator
	switch operator {
	case "": // Simple substitution ${VAR}
		if !exists || isEmpty {
			slog.Warn("undefined variable substituted with empty string",
				"variable", varName,
				"pattern", fmt.Sprintf("${%s}", varName))
			return "", nil
		}
		return value, nil

	case ":-": // Use operand if unset OR empty
		if !exists || isEmpty {
			// Recursively expand the default value
			return interpolateStringWithDepth(operand, env, depth+1)
		}
		return value, nil

	case "-": // Use operand only if unset (not if just empty)
		if !exists {
			// Recursively expand the default value
			return interpolateStringWithDepth(operand, env, depth+1)
		}
		return value, nil

	case ":?": // Error if unset OR empty
		if !exists || isEmpty {
			errMsg := operand
			if errMsg == "" {
				errMsg = fmt.Sprintf("%s: variable required", varName)
			}
			return "", fmt.Errorf("%s", errMsg)
		}
		return value, nil

	case "?": // Error only if unset (not if just empty)
		if !exists {
			errMsg := operand
			if errMsg == "" {
				errMsg = fmt.Sprintf("%s: variable required", varName)
			}
			return "", fmt.Errorf("%s", errMsg)
		}
		return value, nil

	case ":+": // Use operand if VAR is set and non-empty
		if exists && !isEmpty {
			// Recursively expand the replacement value
			return interpolateStringWithDepth(operand, env, depth+1)
		}
		return "", nil

	case "+": // Use operand if VAR is set (even if empty)
		if exists {
			// Recursively expand the replacement value
			return interpolateStringWithDepth(operand, env, depth+1)
		}
		return "", nil

	case ":=", "=": // Set and use operand if unset (Docker Compose treats these as :- and -)
		if operator == ":=" {
			// Same as :-
			if !exists || isEmpty {
				return interpolateStringWithDepth(operand, env, depth+1)
			}
			return value, nil
		} else {
			// Same as -
			if !exists {
				return interpolateStringWithDepth(operand, env, depth+1)
			}
			return value, nil
		}

	default:
		// Unknown operator, return as-is
		return fmt.Sprintf("${%s%s%s}", varName, operator, operand), nil
	}
}
