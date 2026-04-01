package main

import (
	"github.com/t14raptor/go-fast/ast"
)

type ShiftVisitor struct {
	ast.NoopVisitor

	stringDecoder       *StringDecoder
	binaryExprEvaluator *BinaryExprVisitor
}

func shiftArray(shiftIfStmt *ast.IfStatement, strDec *StringDecoder) []string {
	for i := 0; i < len(strDec.table); i++ {
		shiftV := &ShiftVisitor{
			stringDecoder:       strDec,
			binaryExprEvaluator: &BinaryExprVisitor{},
		}
		shiftV.V = shiftV

		clone := shiftIfStmt.Clone()
		clone.VisitChildrenWith(shiftV)
		correct := shiftV.evaluate(clone.Test)

		if !correct {
			strDec.table = append(strDec.table[1:], strDec.table[0])
			continue
		}

		return strDec.table
	}

	panic("unreachable")

	return nil
}

func (v *ShiftVisitor) VisitExpression(n *ast.Expression) {
	n.VisitChildrenWith(v)

	if call, ok := n.Expr.(*ast.CallExpression); ok {

		if len(call.ArgumentList) != 1 {
			return
		}

		callee, ok := call.Callee.Expr.(*ast.Identifier)
		if !ok || callee.Name != "parseInt" {
			return
		}

		arg, ok := call.ArgumentList[0].Expr.(*ast.CallExpression)
		if !ok || len(arg.ArgumentList) == 0 || len(arg.ArgumentList) > 2 {
			return
		}

		_, ok = arg.Callee.Expr.(*ast.Identifier)
		if !ok {
			return
		}

		decoderArg, ok := arg.ArgumentList[0].Expr.(*ast.NumberLiteral)
		if !ok {
			return
		}

		parsed := parseIntJS(v.stringDecoder.Get(int(decoderArg.Value)))
		n.Expr = &ast.NumberLiteral{Value: parsed}
	}
}

func (v *ShiftVisitor) evaluate(test *ast.Expression) bool {
	return v.binaryExprEvaluator.EvaluateNode(test.Expr) == operatorTrue
}
