package main

type DiffRow struct {
	Value  string
	IsDiff bool
}

func compareFiles(a, b map[string]string) (newA, newB map[string]DiffRow) {
	newA = make(map[string]DiffRow)
	newB = make(map[string]DiffRow)

	for k, v := range a {
		param, _ := b[k]
		newA[k] = DiffRow{Value: v, IsDiff: param != v}
		newB[k] = DiffRow{Value: param, IsDiff: param != v}
	}

	for k, v := range b {
		param, _ := a[k]
		newA[k] = DiffRow{Value: param, IsDiff: param != v}
		newB[k] = DiffRow{Value: v, IsDiff: param != v}
	}

	return newA, newB
}
