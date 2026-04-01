package main

import (
	"fmt"

	"github.com/t14raptor/go-fast/ast"
	"github.com/t14raptor/go-fast/token"
)

// uhm need to change this but cba
const undefined = -99999
const operatorTrue = 111111
const operatorFalse = 222222

type BinaryExprVisitor struct {
	ast.NoopVisitor
}

func EvaluateBinaryExpressions(program *ast.Program) {
	evaluator := &BinaryExprVisitor{}
	evaluator.V = evaluator
	program.VisitWith(evaluator)
}

func (e *BinaryExprVisitor) VisitExpression(expr *ast.Expression) {
	expr.VisitChildrenWith(e)

	if expr == nil || expr.Expr == nil {
		return
	}

	if !isPure(expr.Expr) {
		return
	}

	result := e.EvaluateNode(expr.Expr)
	if result == undefined {
		return
	}

	expr.Expr = &ast.NumberLiteral{Value: result}
}
func (e *BinaryExprVisitor) EvaluateNode(node ast.Expr) float64 {
	switch n := node.(type) {
	case *ast.BinaryExpression:
		return e.evaluateBinaryExpression(n)
	case *ast.UnaryExpression:
		return e.evaluateUnaryExpression(n)
	case *ast.NumberLiteral:
		return n.Value
	}
	return undefined
}

func (e *BinaryExprVisitor) evaluateBinaryExpression(expr *ast.BinaryExpression) float64 {
	left := e.EvaluateNode(expr.Left.Expr)
	right := e.EvaluateNode(expr.Right.Expr)

	if left == undefined || right == undefined {
		return undefined
	}

	switch expr.Operator {
	case token.Minus:
		return left - right
	case token.Plus:
		return left + right
	case token.Remainder:
		return float64(int64(left) % int64(right))
	case token.Slash:
		return left / right
	case token.ShiftLeft:
		return float64(int64(left) << int64(right))
	case token.ExclusiveOr:
		return float64(int64(left) ^ int64(right))
	case token.And:
		return float64(int64(left) & int64(right))
	case token.Multiply:
		return left * right
	case token.Or:
		return float64(int64(left) | int64(right))
	case token.UnsignedShiftRight:
		return float64(uint64(left) >> uint64(right))
	case token.StrictEqual:
		if left == right {
			return operatorTrue
		}
		return operatorFalse
	case token.Equal:
		if left == right {
			return operatorTrue
		}
		return operatorFalse
	case token.StrictNotEqual:
		if left != right {
			return operatorTrue
		}
		return operatorFalse
	case token.Less, token.Greater, token.GreaterOrEqual, token.LessOrEqual, token.NotEqual:
		return undefined

	default:
		fmt.Println("unsupported operator")
		panic(expr.Operator)
	}

}

func (e *BinaryExprVisitor) evaluateUnaryExpression(expr *ast.UnaryExpression) float64 {
	operand := e.EvaluateNode(expr.Operand.Expr)
	if operand == undefined {
		return undefined
	}

	switch expr.Operator {
	case token.Plus:
		return +operand
	case token.Minus:
		return -operand
	case token.BitwiseNot:
		return float64(^int64(operand))
	case token.Not, token.Void:
		return undefined
	default:
		fmt.Println("unsupported operator")
		panic(expr.Operator)
	}
}
