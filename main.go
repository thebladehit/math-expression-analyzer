package main

import (
	"bufio"
	"fmt"
	"os"
	an "pzcs-lab1/an"
	as "pzcs-lab1/associate"
	cm "pzcs-lab1/commute"
	df "pzcs-lab1/dataflow"
	pr "pzcs-lab1/parallel"
	pf "pzcs-lab1/postfix"
	sm "pzcs-lab1/simplifier"
	tr "pzcs-lab1/tree"
	"strings"
)

const formsLimit = 5000

var cfg = df.Config{
	Processors: 4,
	Banks:      2,
	Times: map[df.Op]int{
		df.OpAdd: 1,
		df.OpSub: 1,
		df.OpMul: 2,
		df.OpDiv: 4,
		df.OpNeg: 1,
		df.OpFn:  4,
		df.OpMem: 1,
	},
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	lexer := an.NewLexer()
	startState := an.StState
	parser := an.NewParser(startState)
	analyzer := an.NewAnalyzer(lexer, parser)
	postfixer := pf.NewPostfix()
	treeBuilder := tr.NewTreeBuilder()
	simplifier := sm.NewSimplifier()
	parallelizer := pr.NewParallelizer()
	commuter := cm.NewCommuter()
	associator := as.NewAssociator()

	fmt.Print("Введіть вираз: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Помилка читання:", err)
		return
	}

	input = strings.Trim(input, "\n")

	tokens, errs := analyzer.Start(input)
	PrintResult(input, tokens, errs)
	if errs != nil {
		return
	}

	tokens = postfixer.Convert(tokens)
	fmt.Println("\nПостфіксна форма:", TokensToString(tokens))

	tree := treeBuilder.Build(tokens)
	PrintTree("Дерево виразу до оптимізацій", tree)

	tree, optimizations := simplifier.Simplify(tree)
	PrintOptimizations(optimizations)
	PrintTree("Дерево виразу після оптимізацій", tree)

	commutative := commuter.Forms(tree, formsLimit)
	associative := associator.Forms(tree, formsLimit)
	var both []*tr.Node
	for _, f := range commutative {
		both = append(both, associator.Forms(f, max(1, formsLimit/len(commutative)))...)
	}
	both = tr.Unique(both)

	parallel := parallelizer.Parallelize(tree)
	PrintTree("Дерево паралельної форми", parallel)

	classes := Compare(map[string][]*tr.Node{
		"початкова":      {tree},
		"паралельна":     {parallel},
		"комутативність": commutative,
		"асоціативність": associative,
		"обидва закони":  both,
	})
	PrintComparison(classes)

	tree = classes[0].Example
	PrintTree("Оптимальна форма "+tr.ToInfix(tree), tree)

	tasks := df.BuildGraph(tree)
	PrintGraph(tasks)

	bankOf := df.Distribute(tasks, cfg.Banks)
	PrintBanks(bankOf, cfg.Banks)

	res := df.Simulate(tasks, bankOf, cfg)
	PrintGantt(res, cfg.Processors, cfg.Banks)
	PrintMetrics(df.Measure(res, cfg))
}
