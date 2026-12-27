package launcher

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jhyunwoo/ccam/internal/config"
)

// apiVars are the variables that choose how Claude Code authenticates and
// which provider it talks to. An API account drops every inherited one, so
// a key or provider set in the shell cannot leak in or win over its own.
var apiVars = []string{
	"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN",
	"CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR", "CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR",
	"ANTHROPIC_BASE_URL", "ANTHROPIC_MODEL", "ANTHROPIC_UNIX_SOCKET",
	"CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY",
	"CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD",
	"CLAUDE_CODE_USE_MANTLE", "CLAUDE_CODE_USE_GATEWAY",
}

// apiEnv marks the environment of an API key or setup-token account's Claude
// Code: the variables of apiVars in it are that account's, put there by
// useAPI, and not for another account started from inside the session.
const apiEnv = "CCAM_API_ACCOUNT"

// WithoutSessionAuth is environ without the key or token ccam gave the
// session it comes from, if that runs as an API key or setup-token account.
// What the user's own shell sets stays.
func WithoutSessionAuth(environ []string) []string {
	for _, kv := range environ {
		if strings.HasPrefix(kv, apiEnv+"=") {
			return WithoutAuth(environ)
		}
	}
	return environ
}

// WithoutAuth is environ without the variables that choose how Claude Code
// signs in or which provider it uses.
func WithoutAuth(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if name != apiEnv && !contains(apiVars, name) {
			out = append(out, kv)
		}
	}
	return out
}

// keyTimeout bounds a command: key source (a password manager may prompt).
const keyTimeout = 30 * time.Second

// useAPI points the plan of an API account at its endpoint, with the key
// read now from its source; a setup-token account gets its token instead.
// Only the child's environment ever holds either.
//
// A dry run does not read the key: it only checks that an env: source is
// set, and DryRun shows where the key comes from instead of its value.
func (pl *Plan) useAPI(api *config.API, dry bool) error {
	what := secretName(api)
	var key string
	var err error
	if !dry {
		key, err = readSecret(api.KeyFrom, what)
	} else if name, ok := strings.CutPrefix(api.KeyFrom, "env:"); ok && strings.TrimSpace(os.Getenv(name)) == "" {
		err = fmt.Errorf("the %s comes from $%s, which is empty", what, name)
	}
	if err != nil {
		return fmt.Errorf("account %s: %w", pl.Profile.Name, err)
	}
	env := make([]string, 0, len(pl.Env)+3)
	for _, kv := range pl.Env {
		name, _, _ := strings.Cut(kv, "=")
		if !contains(apiVars, name) {
			env = append(env, kv)
		}
	}
	env = append(env, apiEnv+"=1")
	if api.BaseURL != "" {
		env = append(env, "ANTHROPIC_BASE_URL="+api.BaseURL)
	}
	if api.Model != "" {
		env = append(env, "ANTHROPIC_MODEL="+api.Model)
	}
	keyVar := "ANTHROPIC_API_KEY"
	switch api.Auth {
	case config.Bearer:
		keyVar = "ANTHROPIC_AUTH_TOKEN"
	case config.SetupToken:
		keyVar = "CLAUDE_CODE_OAUTH_TOKEN"
	}
	if dry {
		pl.keyVar, pl.keyFrom = keyVar, api.KeyFrom
	} else {
		env = append(env, keyVar+"="+key)
	}
	pl.Env = env
	return nil
}

// secretName is what messages call the secret of api: they never show it.
func secretName(api *config.API) string {
	if api.Token() {
		return "token"
	}
	return "API key"
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ReadAPIKey reads a key from env:NAME or command:COMMAND (run by sh, or cmd on
// Windows; its first line of output is the key).
func ReadAPIKey(from string) (string, error) { return readSecret(from, "API key") }

// ReadSecret is ReadAPIKey for api, whose errors name a setup-token account's
// token as one.
func ReadSecret(api *config.API) (string, error) { return readSecret(api.KeyFrom, secretName(api)) }

// readSecret reads the key or token (what, for errors) from from.
func readSecret(from, what string) (string, error) {
	if name, ok := strings.CutPrefix(from, "env:"); ok {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			return v, nil
		}
		return "", fmt.Errorf("the %s comes from $%s, which is empty", what, name)
	}
	command, ok := strings.CutPrefix(from, "command:")
	if !ok {
		return "", fmt.Errorf("unknown key source %q", from)
	}
	ctx, cancel := context.WithTimeout(context.Background(), keyTimeout)
	defer cancel()
	c := shellCommand(ctx, command)
	c.Stdin, c.Stderr = os.Stdin, os.Stderr // a password manager may ask
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("the %s command failed: %w", what, err)
	}
	key, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if key = strings.TrimSpace(key); key == "" {
		return "", fmt.Errorf("the %s command printed nothing", what)
	}
	return key, nil
}
