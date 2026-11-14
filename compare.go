package main

import (
	"cmp"
	"fmt"
	"slices"

	df "pzcs-lab1/dataflow"
	tr "pzcs-lab1/tree"
)

type formClass struct {
	Law     string
	Example *tr.Node
	Count   int
	M       df.Metrics
}

func measure(n *tr.Node) df.Metrics {
	tasks := df.BuildGraph(n)
	return df.Measure(df.Simulate(tasks, df.Distribute(tasks, cfg.Banks), cfg), cfg)
}

func Compare(sets map[string][]*tr.Node) []formClass {
	type key struct {
		law          string
		t1, tp, used int
	}
	index := map[key]int{}
	var classes []formClass

	for law, forms := range sets {
		for _, f := range forms {
			m := measure(f)
			k := key{law, m.T1, m.Tp, m.Used}
			i, ok := index[k]
			if !ok {
				i = len(classes)
				index[k] = i
				classes = append(classes, formClass{Law: law, Example: f, M: m})
			}
			classes[i].Count++
		}
	}

	slices.SortFunc(classes, func(a, b formClass) int {
		return cmp.Or(
			cmp.Compare(a.M.Tp, b.M.Tp),
			cmp.Compare(b.M.EffUsed, a.M.EffUsed),
			cmp.Compare(a.Law, b.Law),
			cmp.Compare(tr.ToInfix(a.Example), tr.ToInfix(b.Example)),
		)
	})
	return classes
}

func PrintComparison(classes []formClass) {
	fmt.Println()
	fmt.Println(paint("Порівняння еквівалентних форм:", colorBold))
	fmt.Printf("  %-2s  %-14s %6s  %2s  %3s  %3s  %5s  %5s  %s\n",
		"№", "Закон", "Форм", "P", "T1", "Tp", "K", "E", "Приклад форми")
	for i, c := range classes {
		line := fmt.Sprintf("  %-2d  %-14s %6d  %2d  %3d  %3d  %5.2f  %5.2f  %s",
			i+1, c.Law, c.Count, c.M.Used, c.M.T1, c.M.Tp, c.M.Speedup, c.M.EffUsed, tr.ToInfix(c.Example))
		if i == 0 {
			line = paint(line, colorGreen)
		}
		fmt.Println(line)
	}
	fmt.Println(paint("  P – задіяно процесорів, E = K/P", colorDim))
}
