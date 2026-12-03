package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/djcurill/freshies/internal/models"
)

func createJobCfg(i int) models.JobConfig {
	return models.JobConfig{Name: fmt.Sprintf("node-%d", i)}
}

func createJobNodes(t *testing.T, n int) []JobNode {
	t.Helper()
	nodes := []JobNode{}
	for i := range n {
		j := JobNode{JobCfg: createJobCfg(i), NextRun: time.Now().Add(time.Duration(i) * time.Second)}
		nodes = append(nodes, j)
	}
	return nodes
}

func randDuration() time.Duration {
	return time.Duration(1 + rand.IntN(10))
}

func createRandomJobNodes(t *testing.T, n int) []JobNode {
	t.Helper()
	nodes := []JobNode{}
	for i := range n {
		j := JobNode{JobCfg: createJobCfg(i), NextRun: time.Now().Add(randDuration())}
		nodes = append(nodes, j)
	}

	return nodes
}

func expectedJobIdOrder(t *testing.T, nodes []JobNode) []string {
	t.Helper()
	jobIds := []string{}
	sortedNodes := slices.SortedFunc(slices.Values(nodes), func(a, b JobNode) int {
		return a.NextRun.Compare(b.NextRun)
	})
	for _, sn := range sortedNodes {
		jobIds = append(jobIds, sn.JobCfg.Name)
	}
	return jobIds
}

func buildQueue(t *testing.T, nodes []JobNode) *PriorityQueue {
	t.Helper()
	q := &PriorityQueue{}
	for _, n := range nodes {
		q.Insert(n)
	}
	return q
}

func TestQueueSize(t *testing.T) {
	tests := []struct {
		name  string
		nodes []JobNode
		want  int
	}{
		{"single node", createJobNodes(t, 1), 1},
		{"multi size node", createJobNodes(t, 4), 4},
	}

	for _, test := range tests {
		q := buildQueue(t, test.nodes)
		got := q.Size()
		if got != test.want {
			t.Errorf("expected size %d, got %d", test.want, got)
		}
	}
}

func TestQueueOrdering(t *testing.T) {
	randomNodes := createRandomJobNodes(t, 10)
	tests := []struct {
		name  string
		nodes []JobNode
		want  []string
	}{
		{"single node", createJobNodes(t, 1), []string{"node-0"}},
		{"multi size node", createJobNodes(t, 4), []string{"node-0", "node-1", "node-2", "node-3"}},
		{"random nodes", randomNodes, expectedJobIdOrder(t, randomNodes)},
	}

	for _, test := range tests {
		q := buildQueue(t, test.nodes)
		got := []string{}
		for range len(test.nodes) {
			got = append(got, q.Pop().JobCfg.Name)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("got %v, want %v", got, test.want)
		}
	}
}
