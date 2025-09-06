package main

import (
	"fmt"
	"sort"
	"strings"
)

type Node struct {
	name     string
	children map[string]*Node
	keys     []string
}

func main() {
	var n int
	fmt.Scanln(&n)
	fmt.Scan()
	var path string
	var mainNode, currentNode *Node
	mainNode = new(Node)
	for i := 0; i < n; i++ {
		currentNode = mainNode
		fmt.Scanln(&path)
		fmt.Scan()
		nodes := strings.Split(path, "/")
		for j := 0; j < len(nodes); j++ {
			currentNode.name = nodes[j]
			if currentNode.children == nil {
				currentNode.children = make(map[string]*Node)
			}
			if j+1 < len(nodes) {
				if node, ok := currentNode.children[nodes[j+1]]; ok {
					currentNode = node
				} else {
					currentNode.children[nodes[j+1]] = new(Node)
					currentNode.keys = append(currentNode.keys, nodes[j+1])
					currentNode = currentNode.children[nodes[j+1]]
				}
			}
		}
	}
	printNode(mainNode, 0)
}

func printNode(node *Node, level int) {
	for i := 0; i < level; i++ {
		fmt.Print("  ")
	}
	fmt.Println(node.name)
	sort.Strings(node.keys)
	for _, key := range node.keys {
		printNode(node.children[key], level+1)
	}
}
