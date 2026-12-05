package a

type emptyStructAlias = struct{}

var (
	_ map[string]struct{}         // want "use github.com/dowhaus/sets instead of map\\[string\\]struct\\{\\}"
	_ map[int]bool                // want "use github.com/dowhaus/sets instead of map\\[int\\]bool"
	_ map[string]emptyStructAlias // want "use github.com/dowhaus/sets instead of map\\[string\\]emptyStructAlias"
	_ map[string]int              // ok
	_ = make(map[string]bool)     // want "use github.com/dowhaus/sets instead of map\\[string\\]bool"
	//nolint:nosetmap
	_ map[string]bool
)
