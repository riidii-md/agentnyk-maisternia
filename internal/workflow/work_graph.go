package workflow

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// WorkDeclaration describes what the graph promises. Identifiers in paths
// denote invocation sites rather than resource definitions.
type WorkDeclaration struct {
	Version    int               `json:"version"`
	Findings   []string          `json:"findings"`
	Exclusions map[string]string `json:"exclusions"`
	Units      []WorkUnit        `json:"units"`
	Activities []WorkActivity    `json:"activities"`
	Decisions  []WorkDecision    `json:"decisions"`
}

type WorkUnit struct {
	ID        string   `json:"id"`
	Scope     string   `json:"scope"`
	Detail    string   `json:"detail"`
	Findings  []string `json:"findings"`
	DependsOn []string `json:"depends_on"`
	Exits     []string `json:"exits"`
	Effects   []string `json:"effects"`
}

type WorkActivity struct {
	Path   []string `json:"path"`
	Node   string   `json:"node"`
	Units  []string `json:"units"`
	Inputs []string `json:"inputs"`
	Exits  []string `json:"exits"`
	Role   string   `json:"role"`
}

type WorkDecision struct {
	Path    []string `json:"path"`
	Node    string   `json:"node"`
	Units   []string `json:"units"`
	Outputs []string `json:"outputs"`
}

type workAddress struct {
	node     GraphNode
	key      string
	bindings []map[string]string
}

func resolveWork(p Composition, path []string, node string) (GraphNode, string, []map[string]string, error) {
	a, err := walkWork(p, path, node, true)
	if err != nil {
		return GraphNode{}, "", nil, err
	}
	id := node
	if len(path) > 0 {
		g := p.Graph
		digest, err := compositionDigest([]string{"invocation-v1", g.HomeID, g.TaskID, g.RootRunID, strings.Join(path, "/"), node})
		if err != nil {
			return GraphNode{}, "", nil, err
		}
		id = "scope-v1:" + digest
	}
	return a.node, id, a.bindings, nil
}

func staticWorkPath(p Composition, path []string, node string) (string, error) {
	a, err := walkWork(p, path, node, true)
	return a.key, err
}

// walkWork follows only the requested path in a validated graph. Consume
// iteration labels only after loops, since iteration-N is also a legal ID.
func walkWork(p Composition, path []string, leaf string, dynamic bool) (workAddress, error) {
	var a workAddress
	body := p.Graph.Body
	for depth := 1; depth <= 8; depth++ {
		id := leaf
		final := len(path) == 0
		if !final {
			id, path = path[0], path[1:]
		}
		index := slices.IndexFunc(body.Nodes, func(n GraphNode) bool { return n.ID == id })
		if index < 0 {
			return a, fmt.Errorf("unknown work node %q under %q", id, a.key)
		}
		n := body.Nodes[index]
		a.key += id
		var r ResourceContract
		if n.Kind == "phase" || n.Kind == "subflow" {
			i := slices.IndexFunc(p.Resources, func(r ResourceContract) bool { return n.Resource == r.ID && n.ResourceDigest == r.Digest })
			if i < 0 {
				return a, fmt.Errorf("unresolved work resource at %s", a.key)
			}
			r = p.Resources[i]
			for name := range n.InputBindings {
				if !slices.ContainsFunc(r.Inputs, func(port ResourcePort) bool { return name == port.Name }) {
					return a, fmt.Errorf("unknown work input at %s", a.key)
				}
			}
		}
		a.bindings = append(a.bindings, n.InputBindings)
		if final {
			a.node = n
			return a, nil
		}
		switch {
		case n.Kind == "subflow" && r.Kind == "subflow" && r.Body != nil:
			body = *r.Body
		case n.Kind == "loop" && n.Loop != nil:
			if dynamic {
				if len(path) == 0 {
					return a, fmt.Errorf("missing iteration at %s", a.key)
				}
				number, err := strconv.Atoi(strings.TrimPrefix(path[0], "iteration-"))
				if err != nil || number < 1 || number > n.Loop.MaxIterations || path[0] != "iteration-"+strconv.Itoa(number) {
					return a, fmt.Errorf("invalid iteration at %s", a.key)
				}
				path = path[1:]
			}
			body = n.Loop.Body
		default:
			return a, fmt.Errorf("expected loop or subflow at %s", a.key)
		}
		a.key += "/"
	}
	return a, fmt.Errorf("work address exceeds nesting depth")
}
