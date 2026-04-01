package main

import (
	"slices"

	"github.com/t14raptor/go-fast/ast"
)

// TODO: handle all op functions

type OpFunction struct {
	VariableIndexMap []string
	ReturnExpr       *ast.Expression

	// AssignExprs []*ast.AssignExpression
}

type IdentifyOpFunctionsVisitor struct {
	ast.NoopVisitor
	OpFunctions map[ast.Id]OpFunction
}

func ReplaceOpFunctions(p *ast.Program) {
	i := &IdentifyOpFunctionsVisitor{
		OpFunctions: make(map[ast.Id]OpFunction),
	}
	i.V = i
	p.VisitWith(i)

	r := &ReplaceOpFunctionsVisitor{
		OpFunctions: i.OpFunctions,
	}
	r.V = r
	p.VisitWith(r)
}

func (v *IdentifyOpFunctionsVisitor) VisitFunctionDeclaration(n *ast.FunctionDeclaration) {
	n.VisitChildrenWith(v)

	if len(n.Function.Body.List) != 1 || len(n.Function.ParameterList.List) == 0 {
		return
	}

	returnStatement, isReturnStatement := n.Function.Body.List[0].Stmt.(*ast.ReturnStatement)
	if !isReturnStatement {
		return
	}

	if !isPure(returnStatement.Argument.Expr) {
		return
	}

	variableIndexMap := make([]string, len(n.Function.ParameterList.List))
	for i, param := range n.Function.ParameterList.List {
		if id, ok := param.Target.Target.(*ast.Identifier); ok {
			variableIndexMap[i] = id.Name
		}
	}

	v.OpFunctions[n.Function.Name.ToId()] = OpFunction{
		VariableIndexMap: variableIndexMap,
		ReturnExpr:       returnStatement.Argument,
	}
}

type ReplaceOpFunctionsVisitor struct {
	ast.NoopVisitor
	OpFunctions map[ast.Id]OpFunction
}

func (v *ReplaceOpFunctionsVisitor) VisitExpression(n *ast.Expression) {
	if callExpr, ok := n.Expr.(*ast.CallExpression); ok && len(callExpr.ArgumentList) > 0 {
		if callee, ok := callExpr.Callee.Expr.(*ast.Identifier); ok {
			if opFunc, exists := v.OpFunctions[callee.ToId()]; exists {
				n.Expr = v.replaceVariables(opFunc.ReturnExpr, opFunc.VariableIndexMap, callExpr.ArgumentList).Expr
				return
			}
		}
	}

	n.VisitChildrenWith(v)
}

type ReplaceVariablesVisitor struct {
	ast.NoopVisitor
	VariableMap []string
	Args        []ast.Expression

	assignedVars map[ast.Id]*ast.Expression
	Parent       *ReplaceOpFunctionsVisitor
	OpFunctions  map[ast.Id]OpFunction
}

func (v *ReplaceVariablesVisitor) VisitExpression(n *ast.Expression) {
	if n == nil || n.Expr == nil {
		return
	}

	switch expr := n.Expr.(type) {
	case *ast.Identifier:
		if index := slices.Index(v.VariableMap, expr.Name); index != -1 && index < len(v.Args) {
			n.Expr = v.Args[index].Expr
			return
		} else if assigned, ok := v.assignedVars[expr.ToId()]; ok {
			n.Expr = assigned.Expr
			return
		}

	case *ast.CallExpression:
		if calleeId, ok := expr.Callee.Expr.(*ast.Identifier); ok && v.OpFunctions != nil && v.Parent != nil {
			if opFunc, exists := v.OpFunctions[calleeId.ToId()]; exists {
				repl := v.Parent.replaceVariables(opFunc.ReturnExpr, opFunc.VariableIndexMap, expr.ArgumentList)
				n.Expr = repl.Expr
				return
			}
		}
	}

	n.VisitChildrenWith(v)
}

func (v *ReplaceOpFunctionsVisitor) replaceVariables(expr *ast.Expression, variableMap []string, args []ast.Expression) *ast.Expression {
	visitor := &ReplaceVariablesVisitor{
		VariableMap:  variableMap,
		Args:         args,
		assignedVars: make(map[ast.Id]*ast.Expression),
		Parent:       v,
		OpFunctions:  v.OpFunctions,
	}
	visitor.V = visitor

	cpy := expr.Clone()
	cpy.VisitWith(visitor)

	return cpy
}

func isPure(node ast.Expr) bool {
	switch n := node.(type) {
	case *ast.AssignExpression:
		return isPure(n.Right.Expr) && isPure(n.Left.Expr)
	case *ast.BinaryExpression:
		return isPure(n.Left.Expr) && isPure(n.Right.Expr)
	case *ast.UnaryExpression:
		return isPure(n.Operand.Expr)
	case *ast.NumberLiteral, *ast.StringLiteral, *ast.BooleanLiteral:
		return true
	case *ast.ArrayLiteral:
		for _, elem := range n.Value {
			if !isPure(elem.Expr) {
				return false
			}
		}
		return true
	case *ast.ObjectLiteral:
		return true
	case *ast.MemberExpression:
		return isPure(n.Object.Expr)
	case *ast.Identifier:
		return true
	case *ast.CallExpression:
		if !isPure(n.Callee.Expr) {
			return false
		}

		for _, arg := range n.ArgumentList {
			if !isPure(arg.Expr) {
				return false
			}
		}

		return true
	default:
		return false
	}
}
