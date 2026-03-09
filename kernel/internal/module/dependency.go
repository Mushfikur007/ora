package module

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrCircularDependency = errors.New("circular dependency detected")
	ErrMissingDependency  = errors.New("missing required dependency")
	ErrVersionMismatch    = errors.New("dependency version mismatch")
)

// depNode is an adjacency-list graph node.
type depNode struct {
	name     string
	children []string
}

// ResolveDependencies performs a topological sort on module dependencies.
//
// It verifies:
//  1. All required dependencies are installed.
//  2. Installed versions satisfy minimum version constraints.
//  3. No circular dependencies exist.
//
// Returns the load order (dependencies first).
func ResolveDependencies(target *Manifest, installed map[string]*Instance) ([]string, error) {
	graph := make(map[string]*depNode)
	inDegree := make(map[string]int)

	// BFS to build dependency graph starting from target.
	queue := []*Manifest{target}
	visited := make(map[string]bool)

	// For simplicity, we resolve from the target manifest + already-installed metadata.
	// In production, you would fetch manifests for each dependency recursively.
	if err := buildGraph(target, installed, graph, inDegree, queue, visited); err != nil {
		return nil, err
	}

	// Kahn's algorithm for topological sort.
	var startQueue []string
	for name := range graph {
		if inDegree[name] == 0 {
			startQueue = append(startQueue, name)
		}
	}

	var sorted []string
	for len(startQueue) > 0 {
		node := startQueue[0]
		startQueue = startQueue[1:]
		sorted = append(sorted, node)

		for _, child := range graph[node].children {
			inDegree[child]--
			if inDegree[child] == 0 {
				startQueue = append(startQueue, child)
			}
		}
	}

	if len(sorted) != len(graph) {
		return nil, ErrCircularDependency
	}

	return sorted, nil
}

func buildGraph(m *Manifest, installed map[string]*Instance,
	graph map[string]*depNode, inDegree map[string]int,
	queue []*Manifest, visited map[string]bool) error {

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current.Name] {
			continue
		}
		visited[current.Name] = true

		node := &depNode{name: current.Name}
		graph[current.Name] = node
		if _, exists := inDegree[current.Name]; !exists {
			inDegree[current.Name] = 0
		}

		for _, dep := range current.Dependencies {
			inst, ok := installed[dep.Name]
			if !ok {
				if dep.Optional {
					continue
				}
				return fmt.Errorf("%w: %s requires %s", ErrMissingDependency, current.Name, dep.Name)
			}

			if dep.MinVersion != "" && !semverSatisfies(inst.Version, dep.MinVersion) {
				return fmt.Errorf("%w: %s requires %s >= %s, found %s",
					ErrVersionMismatch, current.Name, dep.Name, dep.MinVersion, inst.Version)
			}

			node.children = append(node.children, dep.Name)
			inDegree[dep.Name]++

			// If we haven't visited this dependency, synthesize a minimal manifest for it.
			if !visited[dep.Name] {
				depManifest := &Manifest{Name: dep.Name, Version: inst.Version}
				queue = append(queue, depManifest)
			}
		}
	}

	return nil
}

// semverSatisfies checks if actual >= required using simple major.minor.patch comparison.
func semverSatisfies(actual, required string) bool {
	aMajor, aMinor, aPatch := parseSemver(actual)
	rMajor, rMinor, rPatch := parseSemver(required)

	if aMajor != rMajor {
		return aMajor > rMajor
	}
	if aMinor != rMinor {
		return aMinor > rMinor
	}
	return aPatch >= rPatch
}

func parseSemver(v string) (major, minor, patch int) {
	v = strings.TrimPrefix(v, "v")
	parts := strings.SplitN(v, ".", 3)
	if len(parts) >= 1 {
		major, _ = strconv.Atoi(parts[0])
	}
	if len(parts) >= 2 {
		minor, _ = strconv.Atoi(parts[1])
	}
	if len(parts) >= 3 {
		// Strip pre-release suffixes like "1.0.0-beta"
		patchStr := parts[2]
		if idx := strings.IndexAny(patchStr, "-+"); idx >= 0 {
			patchStr = patchStr[:idx]
		}
		patch, _ = strconv.Atoi(patchStr)
	}
	return
}
