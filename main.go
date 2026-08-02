package main

import (
	"container/heap"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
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

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(*Node))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func buildFreqTable(text string) map[rune]int {
	freqTable := map[rune]int{}
	for _, char := range text {
		freqTable[char] += 1
	}
	return freqTable
}

func printTable(table map[rune]int) {
	for char, count := range table {
		if char == 32 {
			fmt.Printf("%s:\t%d\n", "SPACE", count)
		} else {
			fmt.Printf("%s:\t%d\n", string(char), count)
		}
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
		if n == nil {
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
	path := "./input.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	text := string(data)
	table := buildFreqTable(text)
	root := buildHuffmanTree(table)
	codes := generateCode(root)
	encodedValue := encodeToBytes(text, codes)
	encodedToFile(encodedValue)
	outputString := decodeBytes(encodedValue, root)
	decodedToFile(outputString)
}

func encodeToBytes(s string, codes map[rune]string) []byte {
	var bits strings.Builder
	for _, char := range s {
		bits.WriteString(codes[char])
	}
	bitsStr := bits.String()
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(bitsStr)))
	var out []byte
	out = append(out, header...)
	for i := 0; i < len(bitsStr); i += 8 {
		start := i
		end := start + 8
		end = min(end, len(bitsStr))
		chunk := bitsStr[start:end]
		for len(chunk) < 8 {
			chunk += "0"
		}
		var b byte
		for _, bit := range chunk {
			b <<= 1
			if bit == '1' {
				b |= 1
			}
		}
		out = append(out, b)
	}
	return out
}

func decodeBytes(encodedByte []byte, root *Node) string {
	node := root
	var output strings.Builder
	header := encodedByte[:4]
	data := encodedByte[4:]
	totalBits := binary.BigEndian.Uint32(header)
	bitsRead := 0
	for _, b := range data {
		var bit byte
		for i := 7; i >= 0; i-- {
			if bitsRead == int(totalBits) {
				break
			}
			bitsRead++
			bit = b >> i & 1
			if bit == 1 {
				node = node.Right
			} else {
				node = node.Left
			}
			if node.isLeaf() {
				output.WriteRune(node.Char)
				node = root
			}
		}
	}
	return output.String()
}

func decodedToFile(encodedString string) {
	path := "./decodedValue.txt"
	err := os.WriteFile(path, []byte(encodedString), 0o644)
	if err != nil {
		panic(err)
	}
}

func encodedToFile(out []byte) {
	path := "./encodedValue.txt"
	err := os.WriteFile(path, out, 0o644)
	if err != nil {
		panic(err)
	}
}
