package set

type Set[T comparable] map[T]struct{}

func New[T comparable](items ...T) Set[T] {
	s := make(Set[T], len(items))
	for _, item := range items {
		s.Add(item)
	}
	return s
}

func (s Set[T]) Add(item T) bool {
	if _, exists := s[item]; exists {
		return false
	}
	s[item] = struct{}{}
	return true
}

func (s Set[T]) Remove(item T) bool {
	if s.Contains(item) {
		delete(s, item)
		return true
	} else {
		return false
	}
}

func (s Set[T]) Contains(item T) bool {
	_, ok := s[item]
	return ok
}
