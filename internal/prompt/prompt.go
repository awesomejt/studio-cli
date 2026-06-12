// Package prompt provides simple interactive prompts for init-style commands.
package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

// Ask prints "Label [default]: " and returns the trimmed input, or def if empty.
func Ask(label, def string) string {
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := reader.ReadString('\n')
	v := strings.TrimSpace(line)
	if v == "" {
		return def
	}
	return v
}

// Required prompts until a non-empty value is entered.
func Required(label string) string {
	for {
		v := Ask(label, "")
		if v != "" {
			return v
		}
		fmt.Fprintf(os.Stderr, "  %s is required.\n", label)
	}
}

// Confirm prints "Label [Y/n]: " (or "[y/N]: " when defYes=false) and returns the answer.
func Confirm(label string, defYes bool) bool {
	hint := "Y/n"
	if !defYes {
		hint = "y/N"
	}
	fmt.Printf("%s [%s]: ", label, hint)
	line, _ := reader.ReadString('\n')
	v := strings.TrimSpace(strings.ToLower(line))
	if v == "" {
		return defYes
	}
	return v == "y" || v == "yes"
}
