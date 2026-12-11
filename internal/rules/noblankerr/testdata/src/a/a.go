package a

type customErr struct{}

func (*customErr) Error() string { return "custom" }

var _ error = (*customErr)(nil)

func errFunc() error { return nil }

func valAndErr() (int, error) { return 0, nil }

func concreteErrFunc() *customErr { return nil }

func f() {
	_ = errFunc() // want "do not discard error"

	_, err := valAndErr()
	_ = err // want "do not discard error"

	_, _ = valAndErr() // want "do not discard error"

	v, _ := valAndErr() // want "do not discard error"
	_ = v

	_, _ = 1, errFunc() // want "do not discard error"

	_ = concreteErrFunc() // want "do not discard error"

	// Allowed: non-error blank assignments and nolint suppression.
	_ = 1
	m := map[string]int{"k": 1}
	_, ok := m["k"]
	_ = ok

	_ = errFunc() //nolint:noblankerr
	//nolint:noblankerr
	_, _ = valAndErr()

	if _ = errFunc(); ok { // want "do not discard error"
	}
}
