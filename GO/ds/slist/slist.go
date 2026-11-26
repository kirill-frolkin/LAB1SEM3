package slist

import "strings"

type Node struct {
	Key  string
	Next *Node
}

type List struct {
	Head *Node
	Tail *Node
}

func New() *List { return &List{} }

func (l *List) PushHead(key string) {
	newNode := &Node{Key: key, Next: l.Head}
	l.Head = newNode
	if l.Tail == nil {
		l.Tail = newNode
	}
}

func (l *List) PushTail(key string) {
	newNode := &Node{Key: key, Next: nil}
	if l.Tail == nil {
		l.Head = newNode
		l.Tail = newNode
	} else {
		l.Tail.Next = newNode
		l.Tail = newNode
	}
}

func (l *List) PushBefore(target, key string) bool {
	if l.Head == nil {
		return false
	}
	if l.Head.Key == target {
		l.PushHead(key)
		return true
	}
	curr := l.Head
	for curr.Next != nil && curr.Next.Key != target {
		curr = curr.Next
	}
	if curr.Next == nil {
		return false
	}
	curr.Next = &Node{Key: key, Next: curr.Next}
	return true
}

func (l *List) PushAfter(target, key string) bool {
	curr := l.Head
	for curr != nil && curr.Key != target {
		curr = curr.Next
	}
	if curr == nil {
		return false
	}
	newNode := &Node{Key: key, Next: curr.Next}
	curr.Next = newNode
	if curr == l.Tail {
		l.Tail = newNode
	}
	return true
}

func (l *List) PopHead() string {
	if l.Head == nil {
		return ""
	}
	val := l.Head.Key
	l.Head = l.Head.Next
	if l.Head == nil {
		l.Tail = nil
	}
	return val
}

func (l *List) PopTail() string {
	if l.Head == nil {
		return ""
	}
	if l.Head == l.Tail {
		return l.PopHead()
	}
	curr := l.Head
	for curr.Next != l.Tail {
		curr = curr.Next
	}
	val := l.Tail.Key
	l.Tail = curr
	l.Tail.Next = nil
	return val
}

func (l *List) PopBefore(target string) string {
	if l.Head == nil || l.Head.Next == nil || l.Head.Key == target {
		return ""
	}
	if l.Head.Next.Key == target {
		return l.PopHead()
	}
	curr := l.Head
	for curr.Next != nil && curr.Next.Next != nil && curr.Next.Next.Key != target {
		curr = curr.Next
	}
	if curr.Next == nil || curr.Next.Next == nil {
		return ""
	}
	val := curr.Next.Key
	curr.Next = curr.Next.Next
	return val
}

func (l *List) PopAfter(target string) string {
	curr := l.Head
	for curr != nil && curr.Key != target {
		curr = curr.Next
	}
	if curr == nil || curr.Next == nil {
		return ""
	}
	temp := curr.Next
	val := temp.Key
	curr.Next = temp.Next
	if temp == l.Tail {
		l.Tail = curr
	}
	return val
}

func (l *List) Get(key string) bool {
	curr := l.Head
	for curr != nil {
		if curr.Key == key {
			return true
		}
		curr = curr.Next
	}
	return false
}

func (l *List) Del(key string) {
	if l.Head == nil {
		return
	}
	if l.Head.Key == key {
		l.PopHead()
		return
	}
	curr := l.Head
	for curr.Next != nil && curr.Next.Key != key {
		curr = curr.Next
	}
	if curr.Next != nil {
		temp := curr.Next
		curr.Next = temp.Next
		if temp == l.Tail {
			l.Tail = curr
		}
	}
}

func (l *List) PrintIter() string {
	var parts []string
	for curr := l.Head; curr != nil; curr = curr.Next {
		parts = append(parts, curr.Key)
	}
	return strings.Join(parts, " ")
}

func printRecHelper(node *Node) string {
	if node == nil {
		return ""
	}
	if node.Next == nil {
		return node.Key
	}
	return node.Key + " " + printRecHelper(node.Next)
}

func (l *List) PrintRec() string {
	return printRecHelper(l.Head)
}

func printRevRecHelper(node *Node) string {
	if node == nil {
		return ""
	}
	if node.Next == nil {
		return node.Key
	}
	return printRevRecHelper(node.Next) + " " + node.Key
}

func (l *List) PrintRevRec() string {
	return printRevRecHelper(l.Head)
}
