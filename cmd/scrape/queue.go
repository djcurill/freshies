package main

import (
	"time"

	"github.com/djcurill/freshies/internal/models"
)

type PriorityQueue struct {
	currentSize int
	arr         []JobNode
}

type JobNode struct {
	NextRun time.Time
	JobCfg  models.JobConfig
}

func (j1 JobNode) IsBefore(j2 JobNode) bool {
	return j1.NextRun.Before(j2.NextRun)
}

func (pq *PriorityQueue) Size() int {
	return pq.currentSize
}

func (pq *PriorityQueue) Insert(n JobNode) {
	if pq.arr == nil {
		pq.arr = []JobNode{}
		pq.arr = append(pq.arr, JobNode{})
	}
	pq.arr = append(pq.arr, n)
	pq.currentSize += 1
	pq.PercUp(pq.currentSize)
}

func (pq *PriorityQueue) PercUp(idx int) {
	for idx/2 > 0 {
		cur := pq.arr[idx]
		if cur.IsBefore(pq.arr[idx/2]) {
			pq.arr[idx] = pq.arr[idx/2]
			pq.arr[idx/2] = cur
			idx = idx / 2
		} else {
			return
		}
	}
}

func (pq *PriorityQueue) PercDown(idx int) {
	var val JobNode
	// if 2 * idx > currentsize, there are no children under
	// that node
	for idx*2 <= pq.currentSize {
		mcIdx := pq.minChild(idx)
		val = pq.arr[idx]
		if !val.IsBefore(pq.arr[mcIdx]) {
			pq.arr[idx] = pq.arr[mcIdx]
			pq.arr[mcIdx] = val
			idx = mcIdx
		} else {
			return
		}
	}
}

func (pq *PriorityQueue) minChild(idx int) int {
	if (idx*2)+1 > pq.currentSize {
		return idx * 2
	} else {
		if pq.arr[idx*2].IsBefore(pq.arr[(idx*2)+1]) {
			return idx * 2
		} else {
			return (idx * 2) + 1
		}
	}
}

func (pq *PriorityQueue) removeTail() {
	var zero JobNode
	pq.arr[pq.currentSize] = zero
	pq.arr = pq.arr[:pq.currentSize]
	pq.currentSize -= 1
}

func (pq *PriorityQueue) Pop() JobNode {

	if pq.currentSize == 0 {
		return JobNode{}
	}

	first := pq.arr[1]
	pq.arr[1] = pq.arr[pq.currentSize]
	pq.removeTail()

	pq.PercDown(1)

	return first
}

func (pq *PriorityQueue) Peek() JobNode {
	if pq.Size() > 0 {
		return pq.arr[1]
	}
	return JobNode{}
}
