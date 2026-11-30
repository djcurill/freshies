package main

import (
	"time"
)

type PriorityQueue struct {
	currentSize int
	arr         []JobNode
}

type JobNode struct {
	NextRun time.Time
	JobId   string
}

func (j1 JobNode) IsBefore(j2 JobNode) bool {
	return j1.NextRun.Before(j2.NextRun)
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
	for idx*2 <= pq.currentSize {
		mc := pq.minChild(idx)
		val = pq.arr[idx]
		if val.IsBefore(pq.arr[mc]) {
			pq.arr[idx] = pq.arr[mc]
			pq.arr[mc] = val
		}
		idx = mc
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

func (pq *PriorityQueue) pop() {
	var zero JobNode
	pq.arr[pq.currentSize] = zero
	pq.arr = pq.arr[:pq.currentSize]
	pq.currentSize -= 1
}

func (pq *PriorityQueue) Next() JobNode {

	if pq.currentSize == 0 {
		return JobNode{}
	}

	first := pq.arr[1]
	pq.arr[1] = pq.arr[pq.currentSize]
	pq.pop()

	pq.PercDown(1)

	return first
}
