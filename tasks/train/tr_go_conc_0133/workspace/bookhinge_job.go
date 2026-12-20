package bookhinge

type Job struct{ Book, Leaf, Edge, Sew int }

func seams(j Job) []int {
	switch j.Edge {
	case -1:
		return []int{j.Leaf}
	case 1:
		return []int{j.Leaf}
	default:
		return []int{j.Leaf - 1, j.Leaf}
	}
}
