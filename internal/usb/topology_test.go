package usb

import "testing"

func TestTreeRetainsMissingAndAmbiguousParents(t *testing.T) {
	ds := []Device{{Name: "root", Bus: "1", Path: "0", Class: "09"}, {Name: "hub", Bus: "1", Path: "2", Class: "09"}, {Name: "child", Bus: "1", Path: "2.3", Class: "03"}, {Name: "orphan", Bus: "1", Path: "4.1", Class: "03"}, {Name: "duplicate", Bus: "2", Path: "0", Class: "09"}, {Name: "duplicate2", Bus: "2", Path: "0", Class: "09"}}
	tree := BuildTree(ds)
	if len(tree.Roots) != 1 || tree.Roots[0] != 0 || len(tree.Children[0]) != 1 || tree.Children[0][0] != 1 || len(tree.Children[1]) != 1 || tree.Children[1][0] != 2 {
		t.Fatalf("tree: %+v", tree)
	}
	if len(tree.Unknown) != 3 {
		t.Fatalf("unknown: %+v", tree.Unknown)
	}
}
