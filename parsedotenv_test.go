package meli

import (
	"strings"
	"testing"
)

func TestParsedotenv_EmptyFile(t *testing.T) {
	input := ""
	result := parsedotenv(strings.NewReader(input))

	if len(result) != 0 {
		t.Errorf("Expected empty env map, got %d entries", len(result))
	}
}

func TestParsedotenv_CommentOnly(t *testing.T) {
	input := "# This is a comment"
	result := parsedotenv(strings.NewReader(input))

	if len(result) != 0 {
		t.Errorf("Expected empty env map for comment-only file, got %d entries", len(result))
	}
}

func TestParsedotenv_MultipleComments(t *testing.T) {
	input := `# Comment 1
# Comment 2
# Comment 3`
	result := parsedotenv(strings.NewReader(input))

	if len(result) != 0 {
		t.Errorf("Expected empty env map for multiple comments, got %d entries", len(result))
	}
}

func TestParsedotenv_SimpleKeyValue(t *testing.T) {
	input := "KEY=value"
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "value" {
		t.Errorf("Expected KEY=value, got KEY=%s", result["KEY"])
	}
}

func TestParsedotenv_DoubleQuotes(t *testing.T) {
	input := `KEY="quoted value"`
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "quoted value" {
		t.Errorf("Expected 'quoted value', got '%s'", result["KEY"])
	}
}

func TestParsedotenv_SingleQuotes(t *testing.T) {
	input := `KEY='single quoted'`
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "single quoted" {
		t.Errorf("Expected 'single quoted', got '%s'", result["KEY"])
	}
}

func TestParsedotenv_ExportPrefix(t *testing.T) {
	input := "export KEY=value"
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "value" {
		t.Errorf("Expected KEY=value with export prefix, got KEY=%s", result["KEY"])
	}
}

func TestParsedotenv_ExportWithSpaces(t *testing.T) {
	input := "export   KEY=value"
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "value" {
		t.Errorf("Expected KEY=value with export and spaces, got KEY=%s", result["KEY"])
	}
}

func TestParsedotenv_MultipleVariables(t *testing.T) {
	input := `KEY1=value1
KEY2=value2
KEY3=value3`
	result := parsedotenv(strings.NewReader(input))

	if len(result) != 3 {
		t.Errorf("Expected 3 entries, got %d", len(result))
	}
	if result["KEY1"] != "value1" {
		t.Errorf("Expected KEY1=value1, got KEY1=%s", result["KEY1"])
	}
	if result["KEY2"] != "value2" {
		t.Errorf("Expected KEY2=value2, got KEY2=%s", result["KEY2"])
	}
	if result["KEY3"] != "value3" {
		t.Errorf("Expected KEY3=value3, got KEY3=%s", result["KEY3"])
	}
}

func TestParsedotenv_WhitespaceHandling(t *testing.T) {
	input := "  KEY  =  value  "
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "value" {
		t.Errorf("Expected whitespace trimmed to 'value', got '%s'", result["KEY"])
	}
}

func TestParsedotenv_InlineComment(t *testing.T) {
	input := "KEY=value # inline comment"
	result := parsedotenv(strings.NewReader(input))

	if result["KEY"] != "value" {
		t.Errorf("Expected 'value' (inline comment stripped), got '%s'", result["KEY"])
	}
}

func TestParsedotenv_EmptyValue(t *testing.T) {
	input := "KEY="
	result := parsedotenv(strings.NewReader(input))

	if val, exists := result["KEY"]; !exists {
		t.Error("Expected KEY to exist with empty value")
	} else if val != "" {
		t.Errorf("Expected empty value, got '%s'", val)
	}
}

func TestParsedotenv_DottedKeys(t *testing.T) {
	input := "APP.NAME=myapp"
	result := parsedotenv(strings.NewReader(input))

	if result["APP.NAME"] != "myapp" {
		t.Errorf("Expected APP.NAME=myapp, got APP.NAME=%s", result["APP.NAME"])
	}
}

func TestParsedotenv_MixedCommentsAndValues(t *testing.T) {
	input := `# Header comment
KEY1=value1
# Middle comment
KEY2=value2
# Trailing comment`
	result := parsedotenv(strings.NewReader(input))

	if len(result) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(result))
	}
	if result["KEY1"] != "value1" {
		t.Errorf("Expected KEY1=value1, got KEY1=%s", result["KEY1"])
	}
	if result["KEY2"] != "value2" {
		t.Errorf("Expected KEY2=value2, got KEY2=%s", result["KEY2"])
	}
}

func TestParsedotenv_EscapedNewlineInDoubleQuotes(t *testing.T) {
	input := `KEY="line1\nline2"`
	result := parsedotenv(strings.NewReader(input))

	expected := "line1\nline2"
	if result["KEY"] != expected {
		t.Errorf("Expected escaped newline, got '%s'", result["KEY"])
	}
}

func TestParsedotenv_EscapedReturnInDoubleQuotes(t *testing.T) {
	input := `KEY="value\rreturn"`
	result := parsedotenv(strings.NewReader(input))

	expected := "value\rreturn"
	if result["KEY"] != expected {
		t.Errorf("Expected escaped return, got '%s'", result["KEY"])
	}
}

func TestParsedotenv_BlankLines(t *testing.T) {
	input := `KEY1=value1

KEY2=value2

KEY3=value3`
	result := parsedotenv(strings.NewReader(input))

	if len(result) != 3 {
		t.Errorf("Expected 3 entries (blank lines ignored), got %d", len(result))
	}
}

func TestStrictParse_ValidInput(t *testing.T) {
	input := "KEY=value"
	result, err := strictParse(strings.NewReader(input))

	if err != nil {
		t.Errorf("Expected no error for valid input, got %v", err)
	}
	if result["KEY"] != "value" {
		t.Errorf("Expected KEY=value, got KEY=%s", result["KEY"])
	}
}

func TestStrictParse_InvalidSyntax(t *testing.T) {
	input := "INVALID LINE WITHOUT EQUALS"
	_, err := strictParse(strings.NewReader(input))

	if err == nil {
		t.Error("Expected error for invalid syntax, got nil")
	}
}

func TestStrictParse_EmptyFileNoError(t *testing.T) {
	input := ""
	result, err := strictParse(strings.NewReader(input))

	if err != nil {
		t.Errorf("Expected no error for empty file, got %v", err)
	}
	if len(result) != 0 {
		t.Errorf("Expected empty result, got %d entries", len(result))
	}
}

func TestStrictParse_CommentOnlyNoError(t *testing.T) {
	input := "# Just a comment"
	result, err := strictParse(strings.NewReader(input))

	if err != nil {
		t.Errorf("Expected no error for comment-only file, got %v", err)
	}
	if len(result) != 0 {
		t.Errorf("Expected empty result, got %d entries", len(result))
	}
}

func TestStrictParse_BOMHandling(t *testing.T) {
	// BOM (Byte Order Mark) is bytes 239, 187, 191
	input := string([]byte{239, 187, 191}) + "KEY=value"
	result, err := strictParse(strings.NewReader(input))

	if err != nil {
		t.Errorf("Expected no error with BOM, got %v", err)
	}
	if result["KEY"] != "value" {
		t.Errorf("Expected KEY=value (BOM stripped), got KEY=%s", result["KEY"])
	}
}

func TestParsedotenv_UnderscoresInKeys(t *testing.T) {
	input := "MY_KEY_NAME=value"
	result := parsedotenv(strings.NewReader(input))

	if result["MY_KEY_NAME"] != "value" {
		t.Errorf("Expected MY_KEY_NAME=value, got MY_KEY_NAME=%s", result["MY_KEY_NAME"])
	}
}

func TestParsedotenv_NumericKeys(t *testing.T) {
	input := "KEY123=value"
	result := parsedotenv(strings.NewReader(input))

	if result["KEY123"] != "value" {
		t.Errorf("Expected KEY123=value, got KEY123=%s", result["KEY123"])
	}
}

func TestParsedotenv_SpecialCharsInQuotedValue(t *testing.T) {
	input := `KEY="special !@#$%^&*() chars"`
	result := parsedotenv(strings.NewReader(input))

	expected := "special !@#$%^&*() chars"
	if result["KEY"] != expected {
		t.Errorf("Expected special chars preserved, got '%s'", result["KEY"])
	}
}
