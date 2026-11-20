package main

import (
	"cmp"
	"container/heap"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/runewake2/sisyphus/internal/issues"
)

// issueGraph is "sisyphus graph": the focus issue, every issue below it, and the path above it, or
// with full, every issue connected to it through parent or depends-on in either direction. Edges are the
// links between the drawn issues. Hidden counts the connected issues that are not drawn. Filtered
// counts the issues that the graph would draw, but that a state filter leaves out.
type issueGraph struct {
	Focus    string      `json:"focus"`
	Nodes    []graphNode `json:"nodes"`
	Edges    []graphEdge `json:"edges"`
	Hidden   int         `json:"hidden"`
	Filtered int         `json:"filtered,omitempty"`
}

// graphNode is one issue in the graph. Available is true for an issue that is not closed and has
// no dependency or sub-issue left open, so work on it can start now. Indirect is true for an issue
// that only --full draws: it is linked to the focus, but is not below it or on its path above it.
type graphNode struct {
	Name       string `json:"name"`
	Title      string `json:"title"`
	State      string `json:"state"`
	Available  bool   `json:"available,omitempty"`
	Resolution string `json:"resolution,omitempty"`
	Indirect   bool   `json:"indirect,omitempty"`
}

// graphEdge points from the issue that comes first to the one that comes after: kind "parent" from
// a parent to its sub-issue, and kind "depends-on" from a dependency to the issue that depends on it.
// through names the issues that a state filter leaves out between the two, in order and separated by
// spaces, when the edge stands for a chain of links through them. It is a string, so that an edge can
// be a map key; the JSON has it as the array "through".
type graphEdge struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Kind    string `json:"kind"`
	through string
}

func (e graphEdge) MarshalJSON() ([]byte, error) {
	type plain struct {
		From    string   `json:"from"`
		To      string   `json:"to"`
		Kind    string   `json:"kind"`
		Through []string `json:"through,omitempty"`
	}
	return json.Marshal(plain{From: e.From, To: e.To, Kind: e.Kind, Through: strings.Fields(e.through)})
}

const (
	parentEdge    = "parent"
	dependsOnEdge = "depends-on"
)

// buildGraph finds every issue reachable from name by following parent and depends-on links both
// ways. A link to an issue that does not exist becomes a node with state "?" and is not followed.
// Unless full is set, only name, everything below it, and the path above it are kept, and the
// rest are counted as hidden. With shown, only the issues in those states are drawn, and name; see
// filterStates.
func buildGraph(x *issues.Index, name string, full bool, shown []string) issueGraph {
	all := map[string]graphNode{}
	var edges []graphEdge
	for _, m := range matchingIssues(x, listOptions{states: issues.States}) {
		issue := m.name
		all[issue] = graphNode{Name: issue, Title: m.doc.Get("title"), State: m.doc.Get("state"), Resolution: m.doc.Get("resolution")}
		if parent := x.Canonical(m.doc.Get("parent")); parent != "" {
			edges = append(edges, graphEdge{From: parent, To: issue, Kind: parentEdge})
		}
		for _, dependency := range issues.ParseDependsOn(m.doc.Get("depends-on")) {
			edges = append(edges, graphEdge{From: x.Canonical(dependency), To: issue, Kind: dependsOnEdge})
		}
	}

	// An issue waits on its open dependencies and its open sub-issues. A dependency that does not
	// exist does not block, as in "sisyphus list --blocked".
	blocked := map[string]bool{}
	for _, edge := range edges {
		waiting, on := edge.To, edge.From
		if edge.Kind == parentEdge {
			waiting, on = edge.From, edge.To
		}
		if node, exists := all[on]; exists && node.State != "closed" {
			blocked[waiting] = true
		}
	}
	for issue, node := range all {
		node.Available = node.State != "closed" && !blocked[issue]
		all[issue] = node
	}

	below, above := map[string][]string{}, map[string][]string{}
	for _, edge := range edges {
		below[edge.From] = append(below[edge.From], edge.To)
		above[edge.To] = append(above[edge.To], edge.From)
	}
	// reach walks from name along the given links. A missing issue is reached but not walked from.
	reach := func(links ...map[string][]string) map[string]bool {
		found := map[string]bool{name: true}
		queue := []string{name}
		for len(queue) > 0 {
			next := queue[0]
			queue = queue[1:]
			if _, exists := all[next]; !exists {
				continue
			}
			for _, l := range links {
				for _, neighbor := range l[next] {
					if !found[neighbor] {
						found[neighbor] = true
						queue = append(queue, neighbor)
					}
				}
			}
		}
		return found
	}
	connected := reach(below, above)
	direct := reach(below)
	maps.Copy(direct, reach(above))
	drawn := direct
	if full {
		drawn = connected
	}

	graph := issueGraph{Focus: name, Hidden: len(connected) - len(drawn)}
	var drawnEdges []graphEdge
	for _, edge := range edges {
		if drawn[edge.From] && drawn[edge.To] {
			drawnEdges = append(drawnEdges, edge)
		}
	}
	kept := drawn
	if len(shown) > 0 {
		kept = map[string]bool{}
		for issue := range drawn {
			// A missing issue ("?") stays, so that a broken link is never hidden.
			if node := nodeFor(all, issue); issue == name || node.State == "?" || slices.Contains(shown, node.State) {
				kept[issue] = true
			}
		}
		graph.Filtered = len(drawn) - len(kept)
		drawnEdges = joinThroughFiltered(drawnEdges, kept, all)
	}
	drawn = kept
	graph.Edges = drawnEdges
	slices.SortFunc(graph.Edges, func(a, b graphEdge) int {
		return cmp.Or(strings.Compare(a.From, b.From), strings.Compare(a.To, b.To), strings.Compare(a.Kind, b.Kind))
	})

	// The drawing places nodes in the order they are declared, so declare them in link order: each
	// issue after every issue that links to it, by name among equals. Issues in a cycle go last.
	// The edges are bucketed by their source and the ready issues are a heap, so that a large graph
	// places in linear time instead of scanning every edge for every node.
	waiting := map[string]int{}
	after := map[string][]string{}
	for _, edge := range graph.Edges {
		waiting[edge.To]++
		after[edge.From] = append(after[edge.From], edge.To)
	}
	ready := &nameHeap{}
	for issue := range drawn {
		if waiting[issue] == 0 {
			*ready = append(*ready, issue)
		}
	}
	heap.Init(ready)
	placed := map[string]bool{}
	for ready.Len() > 0 {
		issue := heap.Pop(ready).(string)
		placed[issue] = true
		graph.Nodes = append(graph.Nodes, nodeFor(all, issue))
		for _, to := range after[issue] {
			if waiting[to]--; waiting[to] == 0 {
				heap.Push(ready, to)
			}
		}
	}
	rest := slices.Sorted(maps.Keys(drawn))
	for _, issue := range rest {
		if !placed[issue] {
			graph.Nodes = append(graph.Nodes, nodeFor(all, issue))
		}
	}
	for i, node := range graph.Nodes {
		graph.Nodes[i].Indirect = !direct[node.Name]
	}
	return graph
}

// joinThroughFiltered returns the edges between kept issues. A chain of edges through issues that a
// state filter leaves out becomes one edge, with those issues in Through, when the chain still means
// the same: all parent edges (the last issue is below the first), or all depends-on edges through
// issues that are not closed (the last issue still waits on the first). A closed issue ends a wait,
// and a chain of mixed kinds means neither, so such chains are not drawn.
func joinThroughFiltered(edges []graphEdge, kept map[string]bool, all map[string]graphNode) []graphEdge {
	out := map[string][]graphEdge{}
	for _, edge := range edges {
		out[edge.From] = append(out[edge.From], edge)
	}
	seen := map[graphEdge]bool{}
	var joined []graphEdge
	add := func(edge graphEdge) {
		key := graphEdge{From: edge.From, To: edge.To, Kind: edge.Kind}
		if !seen[key] {
			seen[key] = true
			joined = append(joined, edge)
		}
	}
	for _, edge := range edges {
		if kept[edge.From] && kept[edge.To] {
			add(edge)
		}
	}
	var walk func(from string, edge graphEdge, through []string, visited map[string]bool)
	walk = func(from string, edge graphEdge, through []string, visited map[string]bool) {
		next := edge.To
		if kept[next] {
			if len(through) > 0 {
				add(graphEdge{From: from, To: next, Kind: edge.Kind, through: strings.Join(through, " ")})
			}
			return
		}
		if visited[next] || edge.Kind == dependsOnEdge && nodeFor(all, next).State == "closed" {
			return
		}
		visited[next] = true
		for _, onward := range out[next] {
			if onward.Kind == edge.Kind {
				walk(from, onward, append(through, next), visited)
			}
		}
		delete(visited, next)
	}
	for _, edge := range edges {
		if kept[edge.From] && !kept[edge.To] {
			walk(edge.From, edge, nil, map[string]bool{})
		}
	}
	return joined
}

// nodeFor is issue's node, or a "?" node if the issue does not exist.
func nodeFor(all map[string]graphNode, issue string) graphNode {
	if node, exists := all[issue]; exists {
		return node
	}
	return graphNode{Name: issue, Title: "(missing)", State: "?"}
}

// directory is one subdirectory of the drawn issues: the issues directly in it, and the
// subdirectories below it. Both keep the order of graph.Nodes.
type directory struct {
	name     string
	path     string
	issues   []graphNode
	children []*directory
}

// directoryTree groups the nodes by the directories of their names. The root has no name, and
// holds the issues that are directly below a state directory.
func directoryTree(nodes []graphNode) *directory {
	root := &directory{}
	byPath := map[string]*directory{"": root}
	for _, node := range nodes {
		parent := root
		parts := strings.Split(node.Name, "/")
		for i, part := range parts[:len(parts)-1] {
			path := strings.Join(parts[:i+1], "/")
			child, exists := byPath[path]
			if !exists {
				child = &directory{name: part, path: path}
				byPath[path] = child
				parent.children = append(parent.children, child)
			}
			parent = child
		}
		parent.issues = append(parent.issues, node)
	}
	return root
}

// mermaidSource writes the graph as a Mermaid flowchart. Each subdirectory is a subgraph that holds
// its issues and its subdirectories, so a node shows only the file name of its issue. A solid arrow
// points from a parent to a sub-issue; a dotted arrow points from a dependency to the issue that
// depends on it. Each issue's classes follow its box style in the terminal drawing.
func mermaidSource(graph issueGraph) string {
	ids := map[string]string{}
	for i, node := range graph.Nodes {
		ids[node.Name] = fmt.Sprintf("n%d", i)
	}
	var b strings.Builder
	b.WriteString("graph LR\n")
	groups := 0
	var write func(dir *directory, indent string)
	write = func(dir *directory, indent string) {
		for _, node := range dir.issues {
			fmt.Fprintf(&b, "%s%s[\"%s [%s]\"]\n", indent, ids[node.Name], baseName(node.Name), node.State)
		}
		for _, child := range dir.children {
			fmt.Fprintf(&b, "%ssubgraph g%d[\"%s\"]\n", indent, groups, child.name)
			groups++
			write(child, indent+"    ")
			fmt.Fprintf(&b, "%send\n", indent)
		}
	}
	write(directoryTree(graph.Nodes), "    ")
	for _, edge := range graph.Edges {
		arrow := "-->"
		if edge.Kind == dependsOnEdge {
			arrow = "-.->"
		}
		fmt.Fprintf(&b, "    %s %s %s\n", ids[edge.From], arrow, ids[edge.To])
	}
	members := map[string][]string{}
	for _, node := range graph.Nodes {
		for _, class := range mermaidClasses[issueStyle(graph, node)] {
			members[class] = append(members[class], ids[node.Name])
		}
	}
	for _, class := range []struct{ name, style string }{
		{"focus", "stroke-width:5px"},
		{"available", "stroke-width:3px"},
		{"indirect", "stroke-dasharray:5 3"},
	} {
		if len(members[class.name]) > 0 {
			fmt.Fprintf(&b, "    classDef %s %s\n", class.name, class.style)
			fmt.Fprintf(&b, "    class %s %s\n", strings.Join(members[class.name], ","), class.name)
		}
	}
	return b.String()
}

// mermaidClasses are the Mermaid classes of each issue box style.
var mermaidClasses = map[boxStyle][]string{
	doubleBox:      {"focus"},
	heavyBox:       {"available"},
	dashedBox:      {"indirect"},
	heavyDashedBox: {"available", "indirect"},
}

// hiddenNote tells how many connected issues the graph leaves out, if any.
func hiddenNote(graph issueGraph) string {
	switch graph.Hidden {
	case 0:
		return ""
	case 1:
		return "1 more linked issue is not drawn. Use --full to draw it."
	}
	return fmt.Sprintf("%d more linked issues are not drawn. Use --full to draw them.", graph.Hidden)
}

// filteredNote tells how many issues the state filter leaves out, if any.
func filteredNote(graph issueGraph) string {
	switch graph.Filtered {
	case 0:
		return ""
	case 1:
		return "1 issue in another state is not drawn."
	}
	return fmt.Sprintf("%d issues in other states are not drawn.", graph.Filtered)
}

// nameHeap is a min-heap of issue names: the smallest ready name places next, as the sorted list
// did, without a sort for every placed node.
type nameHeap []string

func (h nameHeap) Len() int           { return len(h) }
func (h nameHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h nameHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *nameHeap) Push(x any)        { *h = append(*h, x.(string)) }
func (h *nameHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
