package stableiter
type Item struct { Key string; Seq int }
type Merge struct { items []Item; i int; last string }
func New(items []Item) *Merge { return &Merge{items: items, i: -1} }
func (m *Merge) Next() (Item, bool) {
	for {
		m.i++
		if m.i >= len(m.items) { return Item{}, false }
		cur := m.items[m.i]
		if cur.Key == m.last { continue }
		m.last = cur.Key
		return cur, true
	}
}
