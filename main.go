package main

import (
	"container/heap"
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
	encodedCode := generateCode(root)
	encodedString := encodeString(text, encodedCode)
	encodedValue := encodeToBytes(text, encodedCode)
	encodedToFile(encodedValue)
	decodedString := decodedString(encodedString, encodedCode)
	decodedToFile(decodedString)
}

func encodeString(s string, codes map[rune]string) string {
	var builder strings.Builder
	for _, char := range s {
		value := codes[char]
		builder.WriteString(value)
		builder.WriteByte(' ')
	}
	return builder.String()
}

func encodeToBytes(s string, codes map[rune]string) []byte {
	var bits strings.Builder
	var out []byte
	for _, char := range s {
		bits.WriteString(codes[char])
	}
	bitsStr := bits.String()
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

func decodedString(encodedString string, encodedCode map[rune]string) string {
	reverse := make(map[string]rune, len(encodedCode))
	for ch, code := range encodedCode {
		reverse[code] = ch
	}
	arr := strings.Split(encodedString, " ")
	var builder strings.Builder
	for _, val := range arr {
		builder.WriteRune(reverse[val])
	}
	return builder.String()
}
