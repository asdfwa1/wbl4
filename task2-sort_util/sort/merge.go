package sort

import (
	"container/heap"
	"sort-util/types"
	"sort-util/utils"
)

type heapItem struct {
	value    string
	sliceIdx int
	itemIdx  int
}

type minHeap struct {
	items []heapItem
	opts  types.SortingOptions
}

func (h minHeap) Len() int {
	return len(h.items)
}

func (h minHeap) Less(i, j int) bool {
	cmp := utils.CompareValues(h.items[i].value, h.items[j].value, h.opts)
	return cmp < 0
}
func (h minHeap) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *minHeap) Push(x interface{}) {
	h.items = append(h.items, x.(heapItem))
}

func (h *minHeap) Pop() interface{} {
	old := h.items
	n := len(old)
	x := old[n-1]
	h.items = old[:n-1]
	return x
}

type maxHeap struct {
	items []heapItem
	opts  types.SortingOptions
}

func (h maxHeap) Len() int {
	return len(h.items)
}

func (h maxHeap) Less(i, j int) bool {
	cmp := utils.CompareValues(h.items[i].value, h.items[j].value, h.opts)
	return cmp > 0
}
func (h maxHeap) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *maxHeap) Push(x interface{}) {
	h.items = append(h.items, x.(heapItem))
}

func (h *maxHeap) Pop() interface{} {
	old := h.items
	n := len(old)
	x := old[n-1]
	h.items = old[:n-1]
	return x
}

func MergeSortedSlices(slices [][]string, opts types.SortingOptions) []string {
	if len(slices) == 0 {
		return []string{}
	}
	if len(slices) == 1 {
		return slices[0]
	}

	totalSize := 0
	validSlices := 0
	for _, slice := range slices {
		if len(slice) > 0 {
			validSlices++
			totalSize += len(slice)
		}
	}

	if validSlices == 0 {
		return []string{}
	}

	if validSlices == 1 {
		for _, slice := range slices {
			if len(slice) > 0 {
				return slice
			}
		}
	}

	var result []string

	if opts.Reverse {
		h := &maxHeap{
			items: make([]heapItem, 0, validSlices),
			opts:  opts,
		}
		heap.Init(h)

		for i, slice := range slices {
			if len(slice) > 0 {
				heap.Push(h, heapItem{
					value:    slice[0],
					sliceIdx: i,
					itemIdx:  0,
				})
			}
		}

		result = make([]string, 0, totalSize)
		for h.Len() > 0 {
			item := heap.Pop(h).(heapItem)
			result = append(result, item.value)

			if item.itemIdx+1 < len(slices[item.sliceIdx]) {
				heap.Push(h, heapItem{
					value:    slices[item.sliceIdx][item.itemIdx+1],
					sliceIdx: item.sliceIdx,
					itemIdx:  item.itemIdx + 1,
				})
			}
		}
	} else {
		h := &minHeap{
			items: make([]heapItem, 0, validSlices),
			opts:  opts,
		}
		heap.Init(h)

		for i, slice := range slices {
			if len(slice) > 0 {
				heap.Push(h, heapItem{
					value:    slice[0],
					sliceIdx: i,
					itemIdx:  0,
				})
			}
		}

		result = make([]string, 0, totalSize)
		for h.Len() > 0 {
			item := heap.Pop(h).(heapItem)
			result = append(result, item.value)

			if item.itemIdx+1 < len(slices[item.sliceIdx]) {
				heap.Push(h, heapItem{
					value:    slices[item.sliceIdx][item.itemIdx+1],
					sliceIdx: item.sliceIdx,
					itemIdx:  item.itemIdx + 1,
				})
			}
		}
	}

	return result
}
