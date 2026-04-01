package main

import (
	"github.com/t14raptor/go-fast/ast"
	"github.com/t14raptor/go-fast/token"
)

// Made this ages ago. no idea wtf is going on..

type ConstPropagation struct {
	ast.NoopVisitor

	scopes               *scopeStack
	currentVarDeclToken  token.Token
	pendingBlockBindings []string
}

type ReplaceConstantsVisitor struct {
	ast.NoopVisitor

	scopes               *scopeStack
	currentVarDeclToken  token.Token
	pendingBlockBindings []string
}

func NewConstPropagation() *ConstPropagation {
	return &ConstPropagation{
		scopes: newScopeStack(),
	}
}

func ConstantPropagation(p *ast.Program) {
	cp := NewConstPropagation()
	cp.V = cp
	p.VisitWith(cp)

	rv := &ReplaceConstantsVisitor{scopes: newScopeStack()}
	rv.V = rv
	p.VisitWith(rv)
}

type scopeKind int

const (
	scopeFunction scopeKind = iota
	scopeBlock
)

type scope struct {
	kind           scopeKind
	bindings       map[string]struct{}
	constants      map[string]*ast.Expression
	assignments    map[string]int
	assignedValues map[string]*ast.Expression
}

type scopeStack struct {
	stack []*scope
}

func newScopeStack() *scopeStack {
	return &scopeStack{}
}

func (s *scopeStack) push(kind scopeKind) {
	s.stack = append(s.stack, &scope{
		kind:           kind,
		bindings:       make(map[string]struct{}),
		constants:      make(map[string]*ast.Expression),
		assignments:    make(map[string]int),
		assignedValues: make(map[string]*ast.Expression),
	})
}

func (s *scopeStack) pop() {
	if len(s.stack) == 0 {
		return
	}
	s.stack = s.stack[:len(s.stack)-1]
}

func (s *scopeStack) current() *scope {
	if len(s.stack) == 0 {
		return nil
	}
	return s.stack[len(s.stack)-1]
}

func (s *scopeStack) nearestFunctionScope() *scope {
	for i := len(s.stack) - 1; i >= 0; i-- {
		if s.stack[i].kind == scopeFunction {
			return s.stack[i]
		}
	}
	return nil
}

func (s *scopeStack) addBinding(scope *scope, name string) {
	if scope == nil || name == "" {
		return
	}
	scope.bindings[name] = struct{}{}
	if scope.assignments == nil {
		scope.assignments = make(map[string]int)
	}
	// preserve any previous assignment count/values (from earlier assignments before declaration)
	if _, ok := scope.assignments[name]; !ok {
		scope.assignments[name] = 0
	}
}

func (s *scopeStack) findBindingScope(name string) *scope {
	for i := len(s.stack) - 1; i >= 0; i-- {
		if _, ok := s.stack[i].bindings[name]; ok {
			return s.stack[i]
		}
	}
	return nil
}

func (s *scopeStack) resolveConstant(name string) (*ast.Expression, bool) {
	for i := len(s.stack) - 1; i >= 0; i-- {
		scope := s.stack[i]
		// if a constant was recorded for this name, return it
		if value, exists := scope.constants[name]; exists && value != nil {
			return value, true
		}
		// if an assigned value was recorded (assignment before declaration), return it
		if val, exists := scope.assignedValues[name]; exists && val != nil {
			return val, true
		}
	}
	return nil, false
}

func (s *scopeStack) clearConstant(name string) {
	if scope := s.findBindingScope(name); scope != nil {
		delete(scope.constants, name)
		delete(scope.assignedValues, name)
		scope.assignments[name] = 0
		return
	}
	// if no binding yet, clear from nearest function scope
	if scope := s.nearestFunctionScope(); scope != nil {
		delete(scope.constants, name)
		delete(scope.assignedValues, name)
		scope.assignments[name] = 0
	}
}

func bindingIdentifiersFromTarget(target ast.Target, out *[]*ast.Identifier) {
	if target == nil {
		return
	}

	switch t := target.(type) {
	case *ast.Identifier:
		*out = append(*out, t)
	case *ast.ArrayPattern:
		for i := range t.Elements {
			bindingIdentifiersFromExpression(&t.Elements[i], out)
		}
		if t.Rest != nil {
			bindingIdentifiersFromExpression(t.Rest, out)
		}
	case *ast.ObjectPattern:
		for _, prop := range t.Properties {
			bindingIdentifiersFromProperty(prop.Prop, out)
		}
		if t.Rest != nil {
			bindingIdentifiersFromExpr(t.Rest, out)
		}
	}
}

func bindingIdentifiersFromProperty(prop ast.Prop, out *[]*ast.Identifier) {
	if prop == nil {
		return
	}

	switch p := prop.(type) {
	case *ast.PropertyShort:
		if p.Name != nil {
			*out = append(*out, p.Name)
		}
	case *ast.PropertyKeyed:
		bindingIdentifiersFromExpression(p.Value, out)
	case *ast.SpreadElement:
		bindingIdentifiersFromExpression(p.Expression, out)
	}
}

func bindingIdentifiersFromExpression(expr *ast.Expression, out *[]*ast.Identifier) {
	if expr == nil || expr.Expr == nil {
		return
	}

	if target, ok := expr.Expr.(ast.Target); ok {
		bindingIdentifiersFromTarget(target, out)
		return
	}

	switch e := expr.Expr.(type) {
	case *ast.AssignExpression:
		bindingIdentifiersFromExpression(e.Left, out)
	}
}

func bindingIdentifiersFromExpr(expr ast.Expr, out *[]*ast.Identifier) {
	if expr == nil {
		return
	}

	if target, ok := expr.(ast.Target); ok {
		bindingIdentifiersFromTarget(target, out)
		return
	}
}

func identifiersToNames(ids []*ast.Identifier) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == nil || id.Name == "" {
			continue
		}
		names = append(names, id.Name)
	}
	return names
}

func isPropagatable(e *ast.Expression) bool {
	if e == nil || e.Expr == nil {
		return false
	}

	switch n := e.Expr.(type) {
	case *ast.NumberLiteral, *ast.StringLiteral, *ast.BooleanLiteral, *ast.NullLiteral, *ast.Identifier:
		return true
	case *ast.UnaryExpression:
		return isPropagatable(n.Operand)
	case *ast.BinaryExpression:
		return isPropagatable(n.Left) && isPropagatable(n.Right)
	}

	return false
}

func (v *ConstPropagation) VisitVariableDeclaration(n *ast.VariableDeclaration) {
	prev := v.currentVarDeclToken
	v.currentVarDeclToken = n.Token
	n.VisitChildrenWith(v)
	v.currentVarDeclToken = prev
}

func (v *ConstPropagation) VisitVariableDeclarator(n *ast.VariableDeclarator) {
	n.VisitChildrenWith(v)

	if n.Target == nil {
		return
	}

	declScope := v.declarationScope()
	for _, name := range v.bindingNamesForTarget(n.Target) {
		v.scopes.addBinding(declScope, name)
		if (n.Initializer == nil || !isPropagatable(n.Initializer)) && declScope != nil {
			delete(declScope.constants, name)
		}
		// preserve any previously recorded assignment count/value when binding is added
		if declScope != nil && declScope.assignments != nil {
			if cnt, ok := declScope.assignments[name]; ok && cnt == 1 {
				if val, ok2 := declScope.assignedValues[name]; ok2 && val != nil {
					declScope.constants[name] = val
				}
			}
		}
	}

	if n.Initializer == nil || !isPropagatable(n.Initializer) {
		return
	}

	if id, ok := n.Target.Target.(*ast.Identifier); ok && declScope != nil {
		declScope.constants[id.Name] = n.Initializer
	}
}

func (v *ConstPropagation) VisitAssignExpression(n *ast.AssignExpression) {
	n.VisitChildrenWith(v)

	left, ok := n.Left.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	// if binding exists, use its scope; otherwise record in nearest function scope
	bindScope := v.scopes.findBindingScope(left.Name)
	if bindScope == nil {
		bindScope = v.scopes.nearestFunctionScope()
	}
	if bindScope == nil {
		// fallback: clear any constants found
		v.scopes.clearConstant(left.Name)
		return
	}

	if bindScope.assignments == nil {
		bindScope.assignments = make(map[string]int)
	}
	bindScope.assignments[left.Name]++
	cnt := bindScope.assignments[left.Name]

	// if this is the first assignment and the RHS is propagatable, record it
	if n.Right != nil && isPropagatable(n.Right) && cnt == 1 {
		bindScope.assignedValues[left.Name] = n.Right
		bindScope.constants[left.Name] = n.Right
		return
	}

	// otherwise, clear any recorded value/constant
	delete(bindScope.assignedValues, left.Name)
	delete(bindScope.constants, left.Name)
}

func (v *ConstPropagation) VisitUpdateExpression(n *ast.UpdateExpression) {
	n.VisitChildrenWith(v)

	operand, ok := n.Operand.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	bindScope := v.scopes.findBindingScope(operand.Name)
	if bindScope == nil {
		v.scopes.clearConstant(operand.Name)
		return
	}
	if bindScope.assignments == nil {
		bindScope.assignments = make(map[string]int)
	}
	bindScope.assignments[operand.Name]++
	delete(bindScope.constants, operand.Name)
}

func (v *ConstPropagation) VisitProgram(n *ast.Program) {
	v.scopes.push(scopeFunction)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitBlockStatement(n *ast.BlockStatement) {
	v.scopes.push(scopeBlock)
	v.applyPendingBlockBindings()
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitCatchStatement(n *ast.CatchStatement) {
	if n.Parameter != nil {
		v.pendingBlockBindings = append(v.pendingBlockBindings, v.bindingNamesForTarget(n.Parameter)...)
	}
	if n.Body != nil {
		n.Body.VisitChildrenWith(v)
	}
}

func (v *ConstPropagation) VisitForStatement(n *ast.ForStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitForInStatement(n *ast.ForInStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitForOfStatement(n *ast.ForOfStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitSwitchStatement(n *ast.SwitchStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitFunctionDeclaration(n *ast.FunctionDeclaration) {
	if n.Function != nil && n.Function.Name != nil {
		v.scopes.addBinding(v.scopes.current(), n.Function.Name.Name)
	}
	n.VisitChildrenWith(v)
}

func (v *ConstPropagation) VisitClassDeclaration(n *ast.ClassDeclaration) {
	if n.Class != nil && n.Class.Name != nil {
		v.scopes.addBinding(v.scopes.current(), n.Class.Name.Name)
	}
	n.VisitChildrenWith(v)
}

func (v *ConstPropagation) VisitFunctionLiteral(n *ast.FunctionLiteral) {
	v.scopes.push(scopeFunction)
	if n.Name != nil {
		v.scopes.addBinding(v.scopes.current(), n.Name.Name)
	}
	for _, name := range v.bindingNamesForParams(n.ParameterList.List) {
		v.scopes.addBinding(v.scopes.current(), name)
	}
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) VisitArrowFunctionLiteral(n *ast.ArrowFunctionLiteral) {
	v.scopes.push(scopeFunction)
	for _, name := range v.bindingNamesForParams(n.ParameterList.List) {
		v.scopes.addBinding(v.scopes.current(), name)
	}
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ConstPropagation) declarationScope() *scope {
	if v.currentVarDeclToken == token.Var {
		if scope := v.scopes.nearestFunctionScope(); scope != nil {
			return scope
		}
	}
	return v.scopes.current()
}

func (v *ConstPropagation) bindingNamesForTarget(target *ast.BindingTarget) []string {
	if target == nil {
		return nil
	}
	var ids []*ast.Identifier
	bindingIdentifiersFromTarget(target.Target, &ids)
	return identifiersToNames(ids)
}

func (v *ConstPropagation) bindingNamesForParams(list ast.VariableDeclarators) []string {
	var ids []*ast.Identifier
	for _, param := range list {
		bindingIdentifiersFromTarget(param.Target.Target, &ids)
	}
	return identifiersToNames(ids)
}

func (v *ConstPropagation) applyPendingBlockBindings() {
	if len(v.pendingBlockBindings) == 0 {
		return
	}
	for _, name := range v.pendingBlockBindings {
		v.scopes.addBinding(v.scopes.current(), name)
	}
	v.pendingBlockBindings = nil
}

func (v *ReplaceConstantsVisitor) VisitAssignExpression(n *ast.AssignExpression) {
	v.visitLHS(n.Left)
	if n.Right != nil {
		n.Right.VisitWith(v)
	}

	id, ok := n.Left.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	bindScope := v.scopes.findBindingScope(id.Name)
	if bindScope == nil {
		bindScope = v.scopes.nearestFunctionScope()
	}
	if bindScope == nil {
		v.scopes.clearConstant(id.Name)
		return
	}
	if bindScope.assignments == nil {
		bindScope.assignments = make(map[string]int)
	}
	bindScope.assignments[id.Name]++
	cnt := bindScope.assignments[id.Name]

	if n.Right != nil && isPropagatable(n.Right) && cnt == 1 {
		bindScope.assignedValues[id.Name] = n.Right
		bindScope.constants[id.Name] = n.Right
		return
	}

	delete(bindScope.assignedValues, id.Name)
	delete(bindScope.constants, id.Name)
}

func (v *ReplaceConstantsVisitor) visitLHS(expr *ast.Expression) {
	if expr == nil || expr.Expr == nil {
		return
	}

	switch e := expr.Expr.(type) {
	case *ast.Identifier:
		return
	case *ast.MemberExpression:
		v.VisitExpression(e.Object)
		v.VisitMemberProperty(e.Property)
	case *ast.UnaryExpression:
		v.VisitExpression(e.Operand)
	case *ast.CallExpression:
		v.VisitExpression(e.Callee)
		for _, arg := range e.ArgumentList {
			v.VisitExpression(&arg)
		}
	default:
		v.VisitExpression(expr)
	}
}

func (v *ReplaceConstantsVisitor) VisitExpression(n *ast.Expression) {
	if n == nil || n.Expr == nil {
		return
	}

	if id, ok := n.Expr.(*ast.Identifier); ok {
		if constant, found := v.scopes.resolveConstant(id.Name); found && constant != nil {
			n.Expr = constant.Clone().Expr
			return
		}
	}
	n.VisitChildrenWith(v)
}

func (v *ReplaceConstantsVisitor) VisitVariableDeclaration(n *ast.VariableDeclaration) {
	prev := v.currentVarDeclToken
	v.currentVarDeclToken = n.Token
	n.VisitChildrenWith(v)
	v.currentVarDeclToken = prev
}

func (v *ReplaceConstantsVisitor) VisitVariableDeclarator(n *ast.VariableDeclarator) {
	if n.Initializer != nil {
		n.Initializer.VisitWith(v)
	}

	if n.Target == nil {
		return
	}

	declScope := v.declarationScope()
	for _, name := range v.bindingNamesForTarget(n.Target) {
		v.scopes.addBinding(declScope, name)
		if (n.Initializer == nil || !isPropagatable(n.Initializer)) && declScope != nil {
			delete(declScope.constants, name)
		}
		if declScope != nil && declScope.assignments != nil {
			if cnt, ok := declScope.assignments[name]; ok && cnt == 1 {
				if val, ok2 := declScope.assignedValues[name]; ok2 && val != nil {
					declScope.constants[name] = val
				}
			}
		}
	}

	if n.Initializer == nil || !isPropagatable(n.Initializer) {
		return
	}

	if id, ok := n.Target.Target.(*ast.Identifier); ok && declScope != nil {
		declScope.constants[id.Name] = n.Initializer
	}
}

func (v *ReplaceConstantsVisitor) VisitUpdateExpression(n *ast.UpdateExpression) {
	v.visitLHS(n.Operand)

	operand, ok := n.Operand.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	bindScope := v.scopes.findBindingScope(operand.Name)
	if bindScope == nil {
		v.scopes.clearConstant(operand.Name)
		return
	}
	if bindScope.assignments == nil {
		bindScope.assignments = make(map[string]int)
	}
	bindScope.assignments[operand.Name]++
	delete(bindScope.constants, operand.Name)
}

func (v *ReplaceConstantsVisitor) VisitProgram(n *ast.Program) {
	v.scopes.push(scopeFunction)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitBlockStatement(n *ast.BlockStatement) {
	v.scopes.push(scopeBlock)
	v.applyPendingBlockBindings()
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitCatchStatement(n *ast.CatchStatement) {
	if n.Parameter != nil {
		v.pendingBlockBindings = append(v.pendingBlockBindings, v.bindingNamesForTarget(n.Parameter)...)
	}
	if n.Body != nil {
		n.Body.VisitChildrenWith(v)
	}
}

func (v *ReplaceConstantsVisitor) VisitForStatement(n *ast.ForStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitForInStatement(n *ast.ForInStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitForOfStatement(n *ast.ForOfStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitSwitchStatement(n *ast.SwitchStatement) {
	v.scopes.push(scopeBlock)
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitFunctionDeclaration(n *ast.FunctionDeclaration) {
	if n.Function != nil && n.Function.Name != nil {
		v.scopes.addBinding(v.scopes.current(), n.Function.Name.Name)
	}
	n.VisitChildrenWith(v)
}

func (v *ReplaceConstantsVisitor) VisitClassDeclaration(n *ast.ClassDeclaration) {
	if n.Class != nil && n.Class.Name != nil {
		v.scopes.addBinding(v.scopes.current(), n.Class.Name.Name)
	}
	n.VisitChildrenWith(v)
}

func (v *ReplaceConstantsVisitor) VisitFunctionLiteral(n *ast.FunctionLiteral) {
	v.scopes.push(scopeFunction)
	if n.Name != nil {
		v.scopes.addBinding(v.scopes.current(), n.Name.Name)
	}
	for _, name := range v.bindingNamesForParams(n.ParameterList.List) {
		v.scopes.addBinding(v.scopes.current(), name)
	}
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) VisitArrowFunctionLiteral(n *ast.ArrowFunctionLiteral) {
	v.scopes.push(scopeFunction)
	for _, name := range v.bindingNamesForParams(n.ParameterList.List) {
		v.scopes.addBinding(v.scopes.current(), name)
	}
	n.VisitChildrenWith(v)
	v.scopes.pop()
}

func (v *ReplaceConstantsVisitor) declarationScope() *scope {
	if v.currentVarDeclToken == token.Var {
		if scope := v.scopes.nearestFunctionScope(); scope != nil {
			return scope
		}
	}
	return v.scopes.current()
}

func (v *ReplaceConstantsVisitor) bindingNamesForTarget(target *ast.BindingTarget) []string {
	if target == nil {
		return nil
	}
	var ids []*ast.Identifier
	bindingIdentifiersFromTarget(target.Target, &ids)
	return identifiersToNames(ids)
}

func (v *ReplaceConstantsVisitor) bindingNamesForParams(list ast.VariableDeclarators) []string {
	var ids []*ast.Identifier
	for _, param := range list {
		bindingIdentifiersFromTarget(param.Target.Target, &ids)
	}
	return identifiersToNames(ids)
}

func (v *ReplaceConstantsVisitor) applyPendingBlockBindings() {
	if len(v.pendingBlockBindings) == 0 {
		return
	}
	for _, name := range v.pendingBlockBindings {
		v.scopes.addBinding(v.scopes.current(), name)
	}
	v.pendingBlockBindings = nil
}
