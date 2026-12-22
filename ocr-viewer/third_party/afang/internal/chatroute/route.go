package chatroute

import (
	"regexp"
	"strings"
)

var Chat = regexp.MustCompile(`^(?:/|/c/[A-Za-z0-9_-]+/?|/(?:u/[0-9]+/)?(?:app(?:/[A-Za-z0-9_-]+)?|prompts/[A-Za-z0-9_-]+)/?)$`)

func Normalize(path string) string {
	if path == "/" {
		return path
	}
	return strings.TrimSuffix(path, "/")
}

func Home(path string) string {
	path, _, _ = strings.Cut(path, "#")
	if !Chat.MatchString(path) {
		return ""
	}
	if path == "/" || strings.HasPrefix(path, "/c/") {
		return "/"
	}
	if prefix, _, ok := strings.Cut(path, "/prompts/"); ok {
		return prefix + "/prompts/new_chat"
	}
	prefix, _, _ := strings.Cut(path, "/app")
	return prefix + "/app"
}
func Named(path, home string) bool {
	return home != "" && Home(path) == home && Normalize(path) != home
}
