package array

type Array struct {
	Data []string
}

func New() *Array {
	return &Array{Data: make([]string, 0)}
}

func (a *Array) PushBack(val string) {
	a.Data = append(a.Data, val)
}

func (a *Array) PushFront(val string) {
	a.Data = append([]string{val}, a.Data...)
}

func (a *Array) InsertAt(idx int, val string) {
	if idx < 0 {
		idx = 0
	}
	if idx > len(a.Data) {
		idx = len(a.Data)
	}
	a.Data = append(a.Data[:idx], append([]string{val}, a.Data[idx:]...)...)
}

func (a *Array) PopBack() {
	if len(a.Data) > 0 {
		a.Data = a.Data[:len(a.Data)-1]
	}
}

func (a *Array) PopFront() {
	if len(a.Data) > 0 {
		a.Data = a.Data[1:]
	}
}

func (a *Array) Get(idx int) string {
	if idx >= 0 && idx < len(a.Data) {
		return a.Data[idx]
	}
	return ""
}

func (a *Array) Set(idx int, val string) bool {
	if idx >= 0 && idx < len(a.Data) {
		a.Data[idx] = val
		return true
	}
	return false
}

func (a *Array) Len() int {
	return len(a.Data)
}

func (a *Array) Del(idx int) {
	if idx >= 0 && idx < len(a.Data) {
		a.Data = append(a.Data[:idx], a.Data[idx+1:]...)
	}
}
