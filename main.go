package main

import (
	"fmt"
	"os"

	"github.com/t14raptor/go-fast/generator"
	"github.com/t14raptor/go-fast/parser"
	"github.com/t14raptor/go-fast/resolver"
)

func main() {
	f, err := os.ReadFile("script.js")
	if err != nil {
		fmt.Println(err)
	}

	p, err := parser.ParseFile(string(f))
	if err != nil {
		panic(err)
	}

	resolver.Resolve(p)
	ConstantPropagation(p)
	ReplaceOpFunctions(p)
	EvaluateBinaryExpressions(p)
	DecodeStrings(p)
	FixWrappers(p)

	os.WriteFile("out.js", []byte(generator.Generate(p)), 0644)
}
