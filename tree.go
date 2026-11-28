package main

import (
	"container/heap"

	bs "github.com/dgryski/go-bitstream"
)

type FrequencyMap = map[byte]int
type HuffNode struct {
	Char   byte
	Weight int
	Left   *HuffNode
	Right  *HuffNode
}

func NewInternal(weight int, left *HuffNode, right *HuffNode) *HuffNode {
	return &HuffNode{
		Weight: weight,
		Left:   left,
		Right:  right,
	}
}

func NewLeaf(char byte, weight int) *HuffNode {
	return &HuffNode{
		Char:   char,
		Weight: weight,
	}
}

func NewFromFrequency(freqMap *FrequencyMap) *HuffNode {

	pq := make(PriorityQueue, len(*freqMap))
	i := 0
	for k, v := range *freqMap {
		pq[i] = NewLeaf(k, v)
		i++
	}

	heap.Init(&pq)

	for len(pq) > 1 {
		first := heap.Pop(&pq).(*HuffNode)
		second := heap.Pop(&pq).(*HuffNode)

		if first.Weight < second.Weight {
			heap.Push(&pq, NewInternal(first.Weight+second.Weight, first, second))
		} else {
			heap.Push(&pq, NewInternal(first.Weight+second.Weight, second, first))
		}

	}

	return pq[0]

}

func (h *HuffNode) isLeaf() bool {
	return h.Left == nil && h.Right == nil
}

func (h *HuffNode) FindNextToken(br *bs.BitReader) (byte, error) {
	if h.isLeaf() {
		return h.Char, nil
	}

	bit, err := br.ReadBit()

	if err != nil {
		return 0, err
	}

	if bit == false {
		return h.Left.FindNextToken(br)
	}
	return h.Right.FindNextToken(br)
}

func (h *HuffNode) Encode(bw *bs.BitWriter) error {
	if h.isLeaf() {
		err := bw.WriteBit(true)

		if err != nil {
			return err
		}

		err = bw.WriteByte(h.Char)

		if err != nil {
			return err
		}

		return nil
	}

	err := bw.WriteBit(false)
	if err != nil {
		return err
	}

	err = h.Left.Encode(bw)
	if err != nil {
		return err
	}

	err = h.Right.Encode(bw)
	if err != nil {
		return err
	}

	return nil
}
