package main

type ByteEncoding struct {
	Freq int
	Code string
	Bits int
}

type HuffTable struct {
	Table map[byte]ByteEncoding
}

func NewTable() *HuffTable {
	return &HuffTable{
		Table: make(map[byte]ByteEncoding),
	}
}

func (tb *HuffTable) BuildTable(tree *HuffNode) {

	tb.exploreNode("", tree)

}

func (tb *HuffTable) exploreNode(prefix string, node *HuffNode) {

	if node.isLeaf() {
		tb.Table[node.Char] = ByteEncoding{
			Freq: node.Weight,
			Code: prefix,
			Bits: len(prefix),
		}
		return
	}

	tb.exploreNode(prefix+"0", node.Left)
	tb.exploreNode(prefix+"1", node.Right)

}
