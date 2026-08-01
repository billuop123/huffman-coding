package main

import (
	"container/heap"
	"fmt"
)

type Node struct {
	Char        rune
	Freq        int
	Left, Right *Node
}

func (n *Node) isLeaf() bool {
	return n.Left == nil && n.Right == nil
}

type PriorityQueue []*Node

func (pq PriorityQueue) Len() int { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].Freq == pq[j].Freq {
		return pq[i].Char < pq[j].Char
	}
	return pq[i].Freq < pq[j].Freq
}
func (pq PriorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*Node))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func buildFreqTable(text string) map[rune]int {
	freqTable := map[rune]int{}
	for _, char := range text {
		if char == 32 {
			continue
		}
		freqTable[char] += 1
	}
	return freqTable
}

func printTable(table map[rune]int) {
	for char, count := range table {
		fmt.Printf("%s:%d\n", string(char), count)
	}
}

func buildHuffmanTree(freq map[rune]int) *Node {
	pq := make(PriorityQueue, 0, len(freq))
	for ch, f := range freq {
		pq = append(pq, &Node{Char: ch, Freq: f})
	}
	heap.Init(&pq)
	if len(pq) == 1 {
		only := pq.Pop().(*Node)
		root := &Node{
			Freq: only.Freq,
			Left: only, Right: nil,
		}
		return root
	}
	for len(pq) > 1 {
		left := heap.Pop(&pq).(*Node)
		right := heap.Pop(&pq).(*Node)
		newNode := &Node{
			Char: 0, Freq: left.Freq + right.Freq,
			Left: left, Right: right,
		}
		heap.Push(&pq, newNode)
	}
	return heap.Pop(&pq).(*Node)
}

func generateCode(root *Node) map[rune]string {
	var walk func(n *Node, prefix string)
	codes := map[rune]string{}
	walk = func(n *Node, prefix string) {
		if root == nil {
			return
		}
		if n.isLeaf() {
			codes[n.Char] = prefix
			return
		}
		walk(n.Left, prefix+"0")
		walk(n.Right, prefix+"1")
	}
	walk(root, "")
	return codes
}

func printCalc(root *Node) {
	if root == nil {
		return
	}
	if root.Char == 0 {
		fmt.Printf("Freq:%d\n", root.Freq)
	} else {
		fmt.Printf("Char:%c\tFreq:%d\n", root.Char, root.Freq)
	}
	printCalc(root.Left)
	printCalc(root.Right)
}

func printCodes(code map[rune]string) {
	for char, code := range code {
		fmt.Printf("%c:\t%s\n", char, code)
	}
}

func main() {
	text := "This is the shit"
	table := buildFreqTable(text)
	printTable(table)
	root := buildHuffmanTree(table)
	encodedCode := generateCode(root)
	printCodes(encodedCode)
}
