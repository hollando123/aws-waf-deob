package main

import "github.com/t14raptor/go-fast/ast"

type WrapperCollectVisitor struct {
	ast.NoopVisitor

	opFunctionWrappers map[ast.Id]map[string]OpFunction
	wrappers           map[ast.Id]map[string]ast.Expr
}

type WrapperReplaceVisitor struct {
	ast.NoopVisitor

	opFunctionWrappers map[ast.Id]map[string]OpFunction
	wrappers           map[ast.Id]map[string]ast.Expr
}

func FixWrappers(p *ast.Program) {
	wrapperCollectV := &WrapperCollectVisitor{
		opFunctionWrappers: make(map[ast.Id]map[string]OpFunction),
		wrappers:           make(map[ast.Id]map[string]ast.Expr),
	}
	wrapperCollectV.V = wrapperCollectV
	p.VisitChildrenWith(wrapperCollectV)

	wrapperReplaceV := &WrapperReplaceVisitor{
		opFunctionWrappers: wrapperCollectV.opFunctionWrappers,
		wrappers:           wrapperCollectV.wrappers,
	}
	wrapperReplaceV.V = wrapperReplaceV
	p.VisitChildrenWith(wrapperReplaceV)

}

func (v *WrapperCollectVisitor) VisitVariableDeclarator(n *ast.VariableDeclarator) {
	n.VisitChildrenWith(v)

	target, ok := n.Target.Target.(*ast.Identifier)
	if !ok || n.Initializer == nil {
		return
	}

	init, ok := n.Initializer.Expr.(*ast.ObjectLiteral)
	if !ok {
		return
	}

	wrapper := make(map[string]ast.Expr)
	opFunctionWrapper := make(map[string]OpFunction)

	for _, prop := range init.Value {
		propertyKeyed, ok := prop.Prop.(*ast.PropertyKeyed)
		if !ok {
			// wrappers only contain keyed properties
			return
		}

		var keyStr string

		switch key := propertyKeyed.Key.Expr.(type) {
		case *ast.StringLiteral:
			keyStr = key.Value
		case *ast.Identifier:
			keyStr = key.Name
		default:
			return
		}

		switch val := propertyKeyed.Value.Expr.(type) {
		case *ast.FunctionLiteral:
			if len(val.Body.List) != 1 {
				continue
			}

			returnStmt, ok := val.Body.List[0].Stmt.(*ast.ReturnStatement)
			if !ok || returnStmt.Argument == nil {
				continue
			}

			if !isPure(returnStmt.Argument.Expr) {
				continue
			}

			variableIndexMap := make([]string, len(val.ParameterList.List))
			for i, param := range val.ParameterList.List {
				if id, ok := param.Target.Target.(*ast.Identifier); ok {
					variableIndexMap[i] = id.Name
				}
			}

			opFunctionWrapper[keyStr] = OpFunction{
				VariableIndexMap: variableIndexMap,
				ReturnExpr:       returnStmt.Argument,
			}
		case *ast.ObjectLiteral, *ast.UnaryExpression:
		default:
			wrapper[keyStr] = val
		}
	}

	if len(wrapper) > 0 {
		v.wrappers[target.ToId()] = wrapper
	}

	if len(opFunctionWrapper) > 0 {
		v.opFunctionWrappers[target.ToId()] = opFunctionWrapper
	}
}

func (v *WrapperReplaceVisitor) VisitExpression(n *ast.Expression) {
	n.VisitChildrenWith(v)

	switch expr := n.Expr.(type) {
	case *ast.CallExpression:
		opFunc, ok := v.isCallToWrapper(expr)
		if !ok || opFunc.ReturnExpr == nil {
			return
		}

		n.Expr = v.replaceVariables(opFunc.ReturnExpr, opFunc.VariableIndexMap, expr.ArgumentList).Expr

	case *ast.MemberExpression:

		for newExpr, ok := v.isWrapperMemberExpr(n.Expr); ok && newExpr != nil; newExpr, ok = v.isWrapperMemberExpr(newExpr) {
			n.Expr = newExpr
		}

		if _, stillMember := n.Expr.(*ast.MemberExpression); !stillMember {
			n.VisitWith(v)
		}

	}
}

// prevent replacing _0x242ff2["label"]++ with 0++
func (v *WrapperReplaceVisitor) VisitUpdateExpression(n *ast.UpdateExpression) {
	n.Operand.VisitChildrenWith(v)
}

func (v *WrapperReplaceVisitor) VisitAssignExpression(n *ast.AssignExpression) {
	n.Left.VisitChildrenWith(v)
	n.Right.VisitWith(v)
}

func memberPropertyKey(property *ast.MemberProperty) (string, bool) {
	if property == nil || property.Prop == nil {
		return "", false
	}

	switch prop := property.Prop.(type) {
	case *ast.ComputedProperty:
		if prop.Expr == nil || prop.Expr.Expr == nil {
			return "", false
		}

		switch key := prop.Expr.Expr.(type) {
		case *ast.StringLiteral:
			return key.Value, true
		case *ast.Identifier:
			return key.Name, true
		}
	case *ast.Identifier:
		return prop.Name, true
	}

	return "", false
}

func (v *WrapperReplaceVisitor) isCallToWrapper(callExpr *ast.CallExpression) (opFunc OpFunction, found bool) {
	callee, ok := callExpr.Callee.Expr.(*ast.MemberExpression)
	if !ok {
		return
	}

	object, ok := callee.Object.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	wrapperMap, ok := v.opFunctionWrappers[object.ToId()]
	if !ok {
		return
	}

	key, ok := memberPropertyKey(callee.Property)
	if !ok {
		return
	}

	opFunc, found = wrapperMap[key]
	return opFunc, found
}

func (v *WrapperReplaceVisitor) isWrapperMemberExpr(expr ast.Expr) (e ast.Expr, found bool) {
	memberExpr, ok := expr.(*ast.MemberExpression)
	if !ok {
		return
	}

	object, ok := memberExpr.Object.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	wrapperMap, ok := v.wrappers[object.ToId()]
	if !ok {
		return
	}

	key, ok := memberPropertyKey(memberExpr.Property)
	if !ok || wrapperMap[key] == nil {
		return
	}

	return wrapperMap[key], true
}

func (v *WrapperReplaceVisitor) replaceVariables(expr *ast.Expression, variableMap []string, args []ast.Expression) *ast.Expression {
	visitor := &ReplaceVariablesVisitor{
		VariableMap: variableMap,
		Args:        args,
	}
	visitor.V = visitor

	cpy := expr.Clone()
	cpy.VisitWith(visitor)

	return cpy
}
