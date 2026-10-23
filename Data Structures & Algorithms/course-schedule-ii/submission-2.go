type Graph map[int][]int

func (g Graph)AddEdge(u,v int){
	g[u] = append(g[u],v)
}

func NewGraph(n int)Graph{
	g := make(Graph)
	for i := range n {
		g[i] = nil
	}
	return g
}

func findOrder(numCourses int, prerequisites [][]int) []int {
    g := NewGraph(numCourses)
	indegree := make([]int,numCourses)
	
	for _,p := range prerequisites {
		g.AddEdge(p[1],p[0])
		indegree[p[0]]++
	}

	var queue []int
	for i,deg := range indegree {
		if deg == 0 {
			queue = append(queue,i)
		}
	}

	var result []int
	for len(queue) > 0 {
		front := queue[0]
		queue = queue[1:]
		
		result = append(result,front)

		for _, neigh := range g[front] {
			indegree[neigh]--
			if indegree[neigh] == 0 {
				queue = append(queue,neigh)
			}
		}

	}

	if len(result) != numCourses {
		return []int{}
	}
	return result
}
