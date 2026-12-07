package compose

import "go.yaml.in/yaml/v3"

const mergeKey = "<<"

// maxMergeDepth stops a merge chain that points back at itself.
const maxMergeDepth = 8

// field returns key's value in a service, following YAML merge keys
// ("<<: *x-common") the way Compose does: the service's own keys win, then
// the merged mappings in order.
func field(n *yaml.Node, key string) *yaml.Node {
	return fieldAt(n, key, 0)
}

func fieldAt(n *yaml.Node, key string, depth int) *yaml.Node {
	if v := lookup(n, key); v != nil || depth >= maxMergeDepth {
		return v
	}
	for _, src := range mergeSources(lookup(n, mergeKey)) {
		if v := fieldAt(src, key, depth+1); v != nil {
			return v
		}
	}
	return nil
}

// mergeSources resolves a merge value: one alias, a list of aliases, or a
// mapping written inline.
func mergeSources(n *yaml.Node) []*yaml.Node {
	switch {
	case n == nil:
		return nil
	case n.Kind == yaml.AliasNode:
		return []*yaml.Node{n.Alias}
	case n.Kind == yaml.SequenceNode:
		var out []*yaml.Node
		for _, item := range n.Content {
			out = append(out, mergeSources(item)...)
		}
		return out
	default:
		return []*yaml.Node{n}
	}
}

// SharesImage reports whether s and other take their image from the same
// place in the file, such as a common anchor. Bumping one bumps both.
func (s Service) SharesImage(other Service) bool {
	return s.at != nil && s.at == other.at
}
