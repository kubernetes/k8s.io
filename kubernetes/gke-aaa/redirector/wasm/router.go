/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed redirects.yaml
var defaultConfigYAML []byte

type Config struct {
	Hosts []HostConfig `yaml:"hosts"`
}

type HostConfig struct {
	Domains []string     `yaml:"domains"`
	Rules   []RuleConfig `yaml:"rules"`
}

type RuleConfig struct {
	Exact        string          `yaml:"exact,omitempty"`
	Prefix       string          `yaml:"prefix,omitempty"`
	Regex        string          `yaml:"regex,omitempty"`
	Schemes      []string        `yaml:"schemes,omitempty"`
	RequireHTTPS bool            `yaml:"requireHTTPS,omitempty"`
	GoGet        *GoGetAction    `yaml:"goGet,omitempty"`
	Redirect     *RedirectAction `yaml:"redirect,omitempty"`
	Reply        *ReplyAction    `yaml:"reply,omitempty"`
	PassThrough  bool            `yaml:"passThrough,omitempty"`
}

type GoGetAction struct {
	ImportPrefix string `yaml:"importPrefix"`
	RepoURL      string `yaml:"repoURL"`
}

type RedirectAction struct {
	Status        uint32 `yaml:"status"`
	Location      string `yaml:"location"`
	PreserveQuery bool   `yaml:"preserveQuery,omitempty"`
}

type ReplyAction struct {
	Status      uint32 `yaml:"status"`
	ContentType string `yaml:"contentType"`
	Body        string `yaml:"body"`
}

type ActionKind int

const (
	ActionPassThrough ActionKind = iota
	ActionRedirect
	ActionReply
)

type Decision struct {
	Kind        ActionKind
	Status      uint32
	Location    string
	ContentType string
	Body        string
}

type compiledRule struct {
	cfg   RuleConfig
	regex *regexp.Regexp
}

type Router struct {
	hosts map[string][]compiledRule
}

func LoadRouter(rawYAML []byte) (*Router, error) {
	if len(strings.TrimSpace(string(rawYAML))) == 0 {
		rawYAML = defaultConfigYAML
	}

	var cfg Config
	if err := yaml.Unmarshal(rawYAML, &cfg); err != nil {
		return nil, fmt.Errorf("parsing redirects YAML: %w", err)
	}

	hosts := make(map[string][]compiledRule)
	for _, hc := range cfg.Hosts {
		compiled := make([]compiledRule, 0, len(hc.Rules))
		for i, rc := range hc.Rules {
			matchCount := 0
			if rc.Exact != "" {
				matchCount++
			}
			if rc.Prefix != "" {
				matchCount++
			}
			if rc.Regex != "" {
				matchCount++
			}
			if matchCount != 1 {
				return nil, fmt.Errorf("domains %v rule %d must set exactly one of exact, prefix, or regex", hc.Domains, i)
			}

			var re *regexp.Regexp
			if rc.Regex != "" {
				var err error
				re, err = regexp.Compile(rc.Regex)
				if err != nil {
					return nil, fmt.Errorf("domains %v rule %d invalid regex %q: %w", hc.Domains, i, rc.Regex, err)
				}
			}

			compiled = append(compiled, compiledRule{
				cfg:   rc,
				regex: re,
			})
		}

		for _, domain := range hc.Domains {
			d := strings.ToLower(strings.TrimSpace(domain))
			hosts[d] = append(hosts[d], compiled...)
		}
	}

	return &Router{hosts: hosts}, nil
}

func (r *Router) Evaluate(authority, rawPath, scheme string) Decision {
	host := authority
	if idx := strings.IndexByte(host, ':'); idx != -1 {
		host = host[:idx]
	}
	host = strings.ToLower(host)

	if rawPath == "" {
		rawPath = "/"
	}
	path := rawPath
	query := ""
	if qIdx := strings.IndexByte(rawPath, '?'); qIdx != -1 {
		path = rawPath[:qIdx]
		query = rawPath[qIdx+1:]
	}
	isHTTPS := strings.EqualFold(scheme, "https")

	rules, ok := r.hosts[host]
	if !ok {
		return Decision{Kind: ActionPassThrough}
	}

	for _, rule := range rules {
		if !schemeMatches(rule.cfg.Schemes, scheme) {
			continue
		}

		matched, vars := matchRule(rule, path)
		if !matched {
			continue
		}
		vars["host"] = host
		vars["path"] = path
		vars["query"] = query
		vars["request_uri"] = rawPath

		if rule.cfg.RequireHTTPS && !isHTTPS {
			return Decision{
				Kind:     ActionRedirect,
				Status:   301,
				Location: fmt.Sprintf("https://%s%s", host, rawPath),
			}
		}

		if rule.cfg.GoGet != nil && hasGoGet(query) {
			prefix := expandVars(rule.cfg.GoGet.ImportPrefix, vars)
			repoURL := expandVars(rule.cfg.GoGet.RepoURL, vars)
			return Decision{
				Kind:        ActionReply,
				Status:      200,
				ContentType: "text/html; charset=utf-8",
				Body:        renderGoImportHTML(prefix, repoURL),
			}
		}

		if rule.cfg.PassThrough {
			return Decision{Kind: ActionPassThrough}
		}

		if rule.cfg.Reply != nil {
			status := rule.cfg.Reply.Status
			if status == 0 {
				status = 200
			}
			ct := rule.cfg.Reply.ContentType
			if ct == "" {
				ct = "text/plain; charset=utf-8"
			}
			return Decision{
				Kind:        ActionReply,
				Status:      status,
				ContentType: ct,
				Body:        expandVars(rule.cfg.Reply.Body, vars),
			}
		}

		if rule.cfg.Redirect != nil {
			status := rule.cfg.Redirect.Status
			if status == 0 {
				status = 302
			}
			loc := expandVars(rule.cfg.Redirect.Location, vars)
			if rule.cfg.Redirect.PreserveQuery && query != "" {
				loc = loc + "?" + query
			}
			return Decision{
				Kind:     ActionRedirect,
				Status:   status,
				Location: loc,
			}
		}
	}

	return Decision{Kind: ActionPassThrough}
}

func schemeMatches(allowed []string, actual string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, s := range allowed {
		if strings.EqualFold(s, actual) {
			return true
		}
	}
	return false
}

func matchRule(rule compiledRule, path string) (bool, map[string]string) {
	switch {
	case rule.cfg.Exact != "":
		if path == rule.cfg.Exact {
			return true, make(map[string]string, 4)
		}
		return false, nil

	case rule.cfg.Prefix != "":
		if strings.HasPrefix(path, rule.cfg.Prefix) {
			return true, make(map[string]string, 4)
		}
		return false, nil

	case rule.regex != nil:
		submatches := rule.regex.FindStringSubmatch(path)
		if submatches == nil {
			return false, nil
		}
		names := rule.regex.SubexpNames()
		vars := make(map[string]string, len(names)+4)
		for i, name := range names {
			if i > 0 && name != "" {
				vars[name] = submatches[i]
			}
		}
		return true, vars
	}
	return false, nil
}

func expandVars(tmpl string, vars map[string]string) string {
	return osExpand(tmpl, func(key string) string {
		return vars[key]
	})
}

// osExpand expands ${var} placeholders while leaving literal $ or {dir}/{file} untouched.
func osExpand(s string, mapping func(string) string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		idx := strings.Index(s[i:], "${")
		if idx == -1 {
			b.WriteString(s[i:])
			break
		}
		b.WriteString(s[i : i+idx])
		start := i + idx + 2
		end := strings.IndexByte(s[start:], '}')
		if end == -1 {
			b.WriteString(s[i+idx:])
			break
		}
		key := s[start : start+end]
		b.WriteString(mapping(key))
		i = start + end + 1
	}
	return b.String()
}

func hasGoGet(query string) bool {
	for query != "" {
		var part string
		if idx := strings.IndexByte(query, '&'); idx != -1 {
			part = query[:idx]
			query = query[idx+1:]
		} else {
			part = query
			query = ""
		}
		if part == "go-get=1" {
			return true
		}
	}
	return false
}

func renderGoImportHTML(prefix, repoURL string) string {
	return fmt.Sprintf(
		"<html><head>"+
			"<meta name=\"go-import\" content=\"%s git %s\">"+
			"<meta name=\"go-source\" content=\"%s %s %s/tree/master{/dir} %s/blob/master{/dir}/{file}#L{line}\">"+
			"</head></html>",
		prefix, repoURL, prefix, repoURL, repoURL, repoURL,
	)
}
