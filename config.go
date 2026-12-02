package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"go.yaml.in/yaml/v3"
)

type entry struct{ Group, Src, Via, Dest string }

func homeDir() (string, error) {
	keys := []string{"HOME"}
	if runtime.GOOS == "windows" {
		keys = []string{"USERPROFILE", "HOME"}
	}
	for _, k := range keys {
		if s := os.Getenv(k); s != "" {
			return s, nil
		}
	}
	return "", fmt.Errorf("home directory is unavailable")
}
func expandPath(s, home string) string {
	if strings.HasPrefix(s, "~/") {
		return filepath.Join(home, s[2:])
	}
	if runtime.GOOS == "windows" && len(s) >= 3 && s[0] == '/' && s[2] == '/' && ((s[1] >= 'a' && s[1] <= 'z') || (s[1] >= 'A' && s[1] <= 'Z')) {
		return string(s[1]) + ":" + s[2:]
	}
	return s
}

// Nodeを使って記述順と型を保持し、アンカー・マージを先に解決する。
// 循環参照と過大な展開はエラーにし、壊れた設定では操作を始めない。
func normalizeYAML(n *yaml.Node, visiting map[*yaml.Node]bool, budget *int) (*yaml.Node, error) {
	*budget--
	if *budget < 0 {
		return nil, fmt.Errorf("YAML expansion limit exceeded")
	}
	if visiting[n] {
		return nil, fmt.Errorf("recursive YAML alias")
	}
	visiting[n] = true
	defer delete(visiting, n)
	if n.Kind == yaml.AliasNode {
		return normalizeYAML(n.Alias, visiting, budget)
	}
	result := *n
	result.Content = nil
	if n.Kind != yaml.MappingNode {
		for _, child := range n.Content {
			c, err := normalizeYAML(child, visiting, budget)
			if err != nil {
				return nil, err
			}
			result.Content = append(result.Content, c)
		}
		return &result, nil
	}
	explicit := map[string]bool{}
	var merges []*yaml.Node
	mergeSeen := false
	for i := 0; i < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if k.Tag == "!!merge" {
			if mergeSeen {
				return nil, fmt.Errorf("duplicate YAML merge key")
			}
			mergeSeen = true
			merged, err := normalizeYAML(v, visiting, budget)
			if err != nil {
				return nil, err
			}
			if merged.Kind == yaml.SequenceNode {
				merges = merged.Content
			} else {
				merges = []*yaml.Node{merged}
			}
			continue
		}
		if k.Kind != yaml.ScalarNode || k.Tag != "!!str" {
			return nil, fmt.Errorf("mapping key must be a string")
		}
		if explicit[k.Value] {
			return nil, fmt.Errorf("duplicate YAML key: %s", k.Value)
		}
		explicit[k.Value] = true
		value, err := normalizeYAML(v, visiting, budget)
		if err != nil {
			return nil, err
		}
		result.Content = append(result.Content, k, value)
	}
	for _, m := range merges {
		if m.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("YAML merge must contain mappings")
		}
		for i := 0; i < len(m.Content); i += 2 {
			k := m.Content[i]
			if !explicit[k.Value] {
				result.Content = append(result.Content, k, m.Content[i+1])
				explicit[k.Value] = true
			}
		}
	}
	return &result, nil
}
func nodeField(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}
func absent(n *yaml.Node) bool {
	return n == nil || n.Tag == "!!null" || (n.Tag == "!!bool" && strings.EqualFold(n.Value, "false"))
}
func field(m *yaml.Node, key, platform string) (string, error) {
	n := nodeField(m, key+"@"+platform)
	if absent(n) {
		n = nodeField(m, key)
	}
	if absent(n) {
		return "", nil
	}
	if n.Kind != yaml.ScalarNode || n.Tag != "!!str" || n.Value == "" {
		return "", fmt.Errorf("%s must be a non-empty string", key)
	}
	return n.Value, nil
}
func parseConfig(data []byte, platform, home, group string, hasGroup bool) ([]entry, error) {
	var doc, extra yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("config must contain one YAML document")
	}
	budget := 100000
	root, err := normalizeYAML(&doc, map[*yaml.Node]bool{}, &budget)
	if err != nil {
		return nil, err
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) != 1 || root.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("config must be a mapping of groups to lists")
	}
	root = root.Content[0]
	if hasGroup && nodeField(root, group) == nil {
		return nil, fmt.Errorf("unknown group: %s", group)
	}
	var entries []entry
	for i := 0; i < len(root.Content); i += 2 {
		name, values := root.Content[i].Value, root.Content[i+1]
		if hasGroup && name != group {
			continue
		}
		if values.Tag == "!!null" {
			continue
		}
		if values.Kind != yaml.SequenceNode {
			return nil, fmt.Errorf("group %s must be a list", name)
		}
		for index, m := range values.Content {
			if m.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("%s[%d]: entry must be a mapping", name, index)
			}
			src, e := field(m, "src", platform)
			if e != nil {
				return nil, fmt.Errorf("%s[%d]: %w", name, index, e)
			}
			dest, e := field(m, "dest", platform)
			if e != nil {
				return nil, fmt.Errorf("%s[%d]: %w", name, index, e)
			}
			if src == "" || dest == "" {
				continue
			}
			via, e := field(m, "via", platform)
			if e != nil {
				return nil, fmt.Errorf("%s[%d]: %w", name, index, e)
			}
			if via != "" {
				via = expandPath(via, home)
			}
			entries = append(entries, entry{name, expandPath(src, home), via, expandPath(dest, home)})
		}
	}
	return entries, nil
}
