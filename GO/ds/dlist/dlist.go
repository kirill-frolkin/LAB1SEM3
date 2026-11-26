package dlist

import "strings"

type Node struct {
	Key  string
	Prev *Node
	Next *Node
}

type List struct {
	Head *Node
	Tail *Node
}

func New() *List { return &List{} }

func (l *List) PushHead(key string) {
	newNode := &Node{Key: key, Prev: nil, Next: l.Head}
	if l.Head != nil {
		l.Head.Prev = newNode
	} else {
		l.Tail = newNode
	}
	l.Head = newNode
}

func (l *List) PushTail(key string) {
	newNode := &Node{Key: key, Prev: l.Tail, Next: nil}
	if l.Tail != nil {
		l.Tail.Next = newNode
	} else {
		l.Head = newNode
	}
	l.Tail = newNode
}

func (l *List) PushBefore(target, key string) bool {
	curr := l.Head
	for curr != nil && curr.Key != target {
		curr = curr.Next
	}
	if curr == nil {
		return false
	}
	if curr == l.Head {
		l.PushHead(key)
		return true
	}
	newNode := &Node{Key: key, Prev: curr.Prev, Next: curr}
	curr.Prev.Next = newNode
	curr.Prev = newNode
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
	if curr == l.Tail {
		l.PushTail(key)
		return true
	}
	newNode := &Node{Key: key, Prev: curr, Next: curr.Next}
	curr.Next.Prev = newNode
	curr.Next = newNode
	return true
}

func (l *List) PopHead() string {
	if l.Head == nil {
		return ""
	}
	val := l.Head.Key
	l.Head = l.Head.Next
	if l.Head != nil {
		l.Head.Prev = nil
	} else {
		l.Tail = nil
	}
	return val
}

func (l *List) PopTail() string {
	if l.Tail == nil {
		return ""
	}
	val := l.Tail.Key
	l.Tail = l.Tail.Prev
	if l.Tail != nil {
		l.Tail.Next = nil
	} else {
		l.Head = nil
	}
	return val
}

func (l *List) PopBefore(target string) string {
	curr := l.Head
	for curr != nil && curr.Key != target {
		curr = curr.Next
	}
	if curr == nil || curr.Prev == nil {
		return ""
	}
	if curr.Prev == l.Head {
		return l.PopHead()
	}
	temp := curr.Prev
	val := temp.Key
	temp.Prev.Next = curr
	curr.Prev = temp.Prev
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
	if curr.Next == l.Tail {
		return l.PopTail()
	}
	temp := curr.Next
	val := temp.Key
	curr.Next = temp.Next
	temp.Next.Prev = curr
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
	curr := l.Head
	for curr != nil {
		if curr.Key == key {
			if curr.Prev != nil {
				curr.Prev.Next = curr.Next
			} else {
				l.Head = curr.Next
			}
			if curr.Next != nil {
				curr.Next.Prev = curr.Prev
			} else {
				l.Tail = curr.Prev
			}
			return
		}
		curr = curr.Next
	}
}

func (l *List) PrintForward() string {
	var parts []string
	for curr := l.Head; curr != nil; curr = curr.Next {
		parts = append(parts, curr.Key)
	}
	return strings.Join(parts, " ")
}

func (l *List) PrintBackward() string {
	var parts []string
	for curr := l.Tail; curr != nil; curr = curr.Prev {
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
