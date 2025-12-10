package colors

import (
	"fmt"
	"strings"
)

func GetColor(name string) string {
	var r, g, b int

	if strings.HasPrefix(name, "#") { // boolean func to test if string (color code) starts with # or not
		if _, err := fmt.Sscanf(name, "#%02x%02x%02x", &r, &g, &b); err == nil {
			// we scan the code starts with # and after making 3 var r g b we make 3 formate or pointers
			// to take %02x for each one and put it in pointer r or g or b
			return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
			// ANSI Escape Code

		}
	}

	if strings.HasPrefix(name, "rgb") {
		if _, err := fmt.Sscanf(name, "rgb(%d, %d, %d)", &r, &g, &b); err == nil {
			return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
		}
	}

	switch strings.ToLower(name) {
	case "red":
		return "\033[31m"
	case "green":
		return "\033[32m"
	case "yellow":
		return "\033[33m"
	case "blue":
		return "\033[34m"
	case "magenta":
		return "\033[35m"
	case "cyan":
		return "\033[36m"
	case "white":
		return "\033[37m"
	case "orange":
		return "\033[38;5;208m"
	default:
		return "\033[0m"
	}
}

func Reset() string {
	return "\033[0m"
}
