package stableiter_test
import ("testing"; "github.com/LYH2263/go-stable-iter/internal/stableiter")
func TestFirstKeyNotSkipped(t *testing.T) {
	items := []stableiter.Item{{"k", 2}, {"k", 1}, {"z", 1}}
	m := stableiter.New(items)
	it, ok := m.Next()
	if !ok || it.Key != "k" || it.Seq != 2 { t.Fatalf("got=%+v", it) }
}
