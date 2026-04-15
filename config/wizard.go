package config

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// RunWizard prompts the user for minimal config (URL + token) and returns a
// populated Config. It does not write anything to disk — callers decide.
func RunWizard(in io.Reader, out io.Writer) (*Config, error) {
	reader := bufio.NewReader(in)

	fmt.Fprintln(out, "Welcome to glide. Let's set up your config.")
	fmt.Fprintln(out)

	url, err := prompt(reader, out, "GitLab URL (e.g. https://gitlab.com)", "")
	if err != nil {
		return nil, err
	}
	if url == "" {
		return nil, fmt.Errorf("gitlab URL is required")
	}

	token, err := prompt(reader, out, "Personal access token (glpat-...)", "")
	if err != nil {
		return nil, err
	}
	if token == "" {
		return nil, fmt.Errorf("token is required")
	}

	defaultProject, err := prompt(reader, out, "Default project (optional, e.g. my-org/my-repo)", "")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		GitlabURL:      strings.TrimRight(url, "/"),
		Token:          token,
		DefaultProject: defaultProject,
	}
	cfg.applyDefaults()
	return cfg, nil
}

func prompt(r *bufio.Reader, out io.Writer, label, def string) (string, error) {
	if def != "" {
		fmt.Fprintf(out, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(out, "%s: ", label)
	}
	line, err := r.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}
