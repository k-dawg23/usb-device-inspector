package usb

import "strconv"

// Tree retains every entry. Entries that cannot be attached to a discovered
// hub are placed in Unknown, rather than assigning an inferred parent.
type Tree struct {
	Roots    []int
	Children map[int][]int
	Unknown  []int
}

func BuildTree(devices []Device) Tree {
	tree := Tree{Children: make(map[int][]int)}
	paths := make(map[string][]int)
	for i, d := range devices {
		p, ok := Topology(d)
		if ok {
			k := topologyKey(p)
			paths[k] = append(paths[k], i)
		}
	}
	attached := make(map[int]bool)
	// A parent must itself be attached. Process in topology depth order.
	for depth := 1; depth <= maxDepth(devices); depth++ {
		for i, d := range devices {
			p, ok := Topology(d)
			if !ok || len(p) != depth {
				continue
			}
			if len(paths[topologyKey(p)]) != 1 {
				continue
			}
			if depth == 1 {
				if d.Classification() == "hub" {
					tree.Roots = append(tree.Roots, i)
					attached[i] = true
				}
				continue
			}
			parent := paths[topologyKey(p[:len(p)-1])]
			if len(parent) == 1 && attached[parent[0]] && devices[parent[0]].Classification() == "hub" {
				tree.Children[parent[0]] = append(tree.Children[parent[0]], i)
				attached[i] = true
			}
		}
	}
	for i := range devices {
		if !attached[i] {
			tree.Unknown = append(tree.Unknown, i)
		}
	}
	return tree
}
func topologyKey(p []uint64) string {
	s := ""
	for _, n := range p {
		s += "/" + strconv.FormatUint(n, 10)
	}
	return s
}
func maxDepth(ds []Device) int {
	n := 0
	for _, d := range ds {
		if p, ok := Topology(d); ok && len(p) > n {
			n = len(p)
		}
	}
	return n
}
