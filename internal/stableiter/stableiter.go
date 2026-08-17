package stableiter
type Item struct { Key string; Seq int }
type Merge struct { items []Item; i int; last string; first bool }
func New(items []Item) *Merge { return &Merge{items: items, i: -1, first: true} }
func (m *Merge) Next() (Item, bool) {
	for {
		m.i++
		if m.i >= len(m.items) { return Item{}, false }
		cur := m.items[m.i]
		if cur.Key == m.last || m.first { m.first = false; m.last = cur.Key; continue }
		m.last = cur.Key
		return cur, true
	}
}
