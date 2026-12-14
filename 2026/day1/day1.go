package day1

import (
	"container/heap"

	"github.com/pretz0za/advent-of-code/2026/pkg/ds"
)

func MostCommonK(arr []int, k int) []int {
	counts := make([]int, 900)

	for _, num := range arr {
		counts[num-100] += 1
	}

	h := &ds.FreqHeap{nil, false}
	heap.Init(h)

	for i, count := range counts {
		if count != 0 {
			heap.Push(h, ds.FreqItem{Freq: count, Item: i + 100})
		}
	}

	topk := make([]int, k)
	for i := range k {
		topk[i] = heap.Pop(h).(ds.FreqItem).Item.(int)
	}

	return topk
}

func LeastCommonK(arr []int, k int) []int {
	counts := make([]int, 900)

	for _, num := range arr {
		counts[num-100] += 1
	}

	h := &ds.FreqHeap{nil, true}
	heap.Init(h)

	for i, count := range counts {
		if count != 0 {
			heap.Push(h, ds.FreqItem{Freq: count, Item: i + 100})
		}
	}

	topk := make([]int, k)
	for i := range k {
		topk[i] = heap.Pop(h).(ds.FreqItem).Item.(int)
	}

	return topk
}
