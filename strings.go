package main

import (
	"fmt"

	"github.com/t14raptor/go-fast/ast"
)

type StringParseVisitor struct {
	ast.NoopVisitor

	mainDecoderFunctionId ast.Id
	decoders              map[ast.Id]*Decoder
	strArrays             map[ast.Id]*ast.ArrayLiteral
}

type Decoder struct {
	decrement          int
	strArrayFunctionId ast.Id
	shiftIfStmt        *ast.IfStatement
	strArray           []string
}

type StringReplacerVisitor struct {
	ast.NoopVisitor

	decoders              map[ast.Id]*Decoder
	strDecoders           map[ast.Id]*StringDecoder
	mainDecoderFunctionId ast.Id
}

func DecodeStrings(p *ast.Program) {
	parseV := &StringParseVisitor{
		decoders:  make(map[ast.Id]*Decoder),
		strArrays: make(map[ast.Id]*ast.ArrayLiteral),
	}
	parseV.V = parseV
	p.VisitChildrenWith(parseV)

	replaceV := &StringReplacerVisitor{
		decoders:              parseV.decoders,
		strDecoders:           make(map[ast.Id]*StringDecoder),
		mainDecoderFunctionId: parseV.mainDecoderFunctionId,
	}
	replaceV.V = replaceV
	mainDecoder := parseV.decoders[replaceV.mainDecoderFunctionId]

	// if id == mainDecoder.strArrayFunctionId {
	// 	continue
	// }

	var mainStrArray []string
	for _, el := range parseV.strArrays[mainDecoder.strArrayFunctionId].Value {
		switch expr := el.Expr.(type) {
		case *ast.StringLiteral:
			mainStrArray = append(mainStrArray, expr.Value)
		case *ast.CallExpression:
			callee, ok := expr.Callee.Expr.(*ast.Identifier)
			if !ok || callee.ToId() != parseV.mainDecoderFunctionId {
				continue
			}

			fmt.Println(decodeObfuscated(mainDecoder.strArray[int(expr.ArgumentList[0].Expr.(*ast.NumberLiteral).Value)]))
			mainStrArray = append(mainStrArray, decodeObfuscated(mainDecoder.strArray[int(expr.ArgumentList[0].Expr.(*ast.NumberLiteral).Value)]))
		}
	}

	replaceV.strDecoders[replaceV.mainDecoderFunctionId] = NewDecoder(mainStrArray, replaceV.decoders[replaceV.mainDecoderFunctionId].decrement)

	p.VisitChildrenWith(replaceV)

	delete(replaceV.decoders, replaceV.mainDecoderFunctionId)

	for id, decoder := range replaceV.decoders {
		var strArray []string
		for _, el := range parseV.strArrays[decoder.strArrayFunctionId].Value {
			switch expr := el.Expr.(type) {
			case *ast.StringLiteral:
				strArray = append(strArray, expr.Value)
			default:
				fmt.Printf("unexpected expression type in string array for decoder %T\n", expr)
				panic("unexpected expression type in string array")
			}
		}

		correctStrArray := shiftArray(decoder.shiftIfStmt, NewDecoder(strArray, decoder.decrement))
		replaceV.strDecoders[id] = NewDecoder(correctStrArray, decoder.decrement)
	}

	p.VisitChildrenWith(replaceV)

}

func (v *StringParseVisitor) VisitFunctionDeclaration(n *ast.FunctionDeclaration) {
	n.VisitChildrenWith(v)

	if len(n.Function.Body.List) < 2 || n.Function.Name == nil {
		return
	}

	varDeclaration, ok := n.Function.Body.List[0].Stmt.(*ast.VariableDeclaration)
	if !ok || len(varDeclaration.List) == 0 {
		return
	}

	for _, varDecl := range varDeclaration.List {
		if varDecl.Initializer == nil {
			continue
		}

		switch initializer := varDecl.Initializer.Expr.(type) {
		case *ast.CallExpression:
			v.parseDecodingFunc(n, initializer)
		case *ast.ArrayLiteral:
			v.parseStrArray(n, initializer)
		}
	}
}

/*
TODO: parse all differnet variants of the deocder functions

// decrement:  0x0
// strArray: _0x43a3e1
// decodeFunctionId: a0_0x215c

	function a0_0x215c(_0x5adaa6, _0x215c6a) {
	    var _0x43a3e1 = a0_0x5ada();
	    return (a0_0x215c = function (_0x34eac3, _0x42b009) {
	        _0x34eac3 = _0x34eac3 - 0x0;
	        var _0xfa4a77 = _0x43a3e1[_0x34eac3];
	        if (a0_0x215c['OmdtaV'] === undefined) {
	            var _0x2d4dc5 = function (_0x146b90) {
	                var _0x190e73 = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+/=';
	                var _0x31a495 = '', _0x1b0b44 = '';
	                for (var _0x564d41 = 0x0, _0x3bd449, _0x1c9605, _0x514b24 = 0x0; _0x1c9605 = _0x146b90['charAt'](_0x514b24++); ~_0x1c9605 && (_0x3bd449 = 0x0 % 0x4 ? _0x3bd449 * 0x40 + _0x1c9605 : _0x1c9605, _0x564d41++ % 0x4) ? _0x31a495 += String['fromCharCode'](0xff & _0x3bd449 >> (-0x2 * _0x564d41 & 0x6)) : 0x0) {
	                    _0x1c9605 = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+/='['indexOf'](_0x1c9605);
	                }
	                for (var _0x3e2342 = 0x0, _0x534fd3 = _0x31a495['length']; _0x3e2342 < _0x534fd3; _0x3e2342++) {
	                    _0x1b0b44 += '%' + ('00' + _0x31a495['charCodeAt'](_0x3e2342)['toString'](0x10))['slice'](-0x2);
	                }
	                return decodeURIComponent(_0x1b0b44);
	            };
	            a0_0x215c['SQywNY'] = _0x2d4dc5, _0x5adaa6 = arguments, a0_0x215c['OmdtaV'] = !(![]);
	        }
	        var _0x91e6e8 = _0x43a3e1[0x0], _0x5165e9 = _0x34eac3 + _0x91e6e8, _0x419ab3 = _0x5adaa6[_0x34eac3 + _0x91e6e8];
	        return (!_0x419ab3 ? (_0xfa4a77 = a0_0x215c['SQywNY'](_0xfa4a77), _0x5adaa6[_0x34eac3 + _0x91e6e8] = _0xfa4a77) : _0xfa4a77 = _0x419ab3, _0xfa4a77);
	    }, a0_0x215c(_0x5adaa6, _0x215c6a));
	}
*/
func (v *StringParseVisitor) parseDecodingFunc(n *ast.FunctionDeclaration, initializer *ast.CallExpression) {

	returnStmt, ok := n.Function.Body.List[1].Stmt.(*ast.ReturnStatement)
	if !ok {
		return
	}

	sequenceExpr, ok := returnStmt.Argument.Expr.(*ast.SequenceExpression)
	if !ok || len(sequenceExpr.Sequence) != 2 {
		return
	}

	assignExpr, ok := sequenceExpr.Sequence[0].Expr.(*ast.AssignExpression)
	if !ok {
		return
	}

	funcLit, ok := assignExpr.Right.Expr.(*ast.FunctionLiteral)
	if !ok || len(funcLit.Body.List) < 3 {
		return
	}

	switch stmt := funcLit.Body.List[0].Stmt.(type) {
	case *ast.VariableDeclaration:
		for _, varDecl := range stmt.List {
			if varDecl.Initializer == nil {
				continue
			}

			memberExpr, ok := varDecl.Initializer.Expr.(*ast.MemberExpression)
			if !ok {
				continue
			}

			prop, ok := memberExpr.Property.Prop.(*ast.ComputedProperty)
			if !ok {
				continue
			}

			assignExpr, ok := prop.Expr.Expr.(*ast.AssignExpression)
			if !ok {
				continue
			}

			right, ok := assignExpr.Right.Expr.(*ast.NumberLiteral)
			if !ok {
				continue
			}

			if v.decoders[n.Function.Name.ToId()] == nil {
				v.decoders[n.Function.Name.ToId()] = &Decoder{}
			}

			v.decoders[n.Function.Name.ToId()].decrement = int(right.Value)
			v.decoders[n.Function.Name.ToId()].strArrayFunctionId = initializer.Callee.Expr.(*ast.Identifier).ToId()
		}
	case *ast.ExpressionStatement:
		exprStmtAssign, ok := stmt.Expression.Expr.(*ast.AssignExpression)
		if !ok {
			return
		}

		binaryExpr, ok := exprStmtAssign.Right.Expr.(*ast.BinaryExpression)
		if !ok {
			return
		}

		numLit, ok := binaryExpr.Right.Expr.(*ast.NumberLiteral)
		if !ok {
			return
		}

		v.mainDecoderFunctionId = n.Function.Name.ToId()
		if v.decoders[n.Function.Name.ToId()] == nil {
			v.decoders[n.Function.Name.ToId()] = &Decoder{}
		}

		v.decoders[n.Function.Name.ToId()].decrement = int(numLit.Value)
		v.decoders[n.Function.Name.ToId()].strArrayFunctionId = initializer.Callee.Expr.(*ast.Identifier).ToId()
	}
}

// strArray functions are the functions returning the arrays containing the strings
/*
	function a0_0x5ada() {
	    var _0x2874a0 = ['...'];
	    a0_0x5ada = function () {
	        return _0x2874a0;
	    };
	    return a0_0x5ada();
	}


	function _0x4ae9ec() {
		var _0x15a44e = a0_0x215c, _0x224cf1 = ['...'];
		return (_0x4ae9ec = function () {
			return _0x224cf1;
		})();
	}
*/
func (v *StringParseVisitor) parseStrArray(n *ast.FunctionDeclaration, initializer *ast.ArrayLiteral) {
	if len(n.Function.Body.List) > 3 || len(n.Function.Body.List) < 2 || len(initializer.Value) == 0 {
		return
	}

	// var strArray []string
	// for _, el := range initializer.Value {
	// 	switch expr := el.Expr.(type) {
	// 	case *ast.StringLiteral:
	// 		strArray = append(strArray, expr.Value)
	// 	default:
	// 		return
	// 	}
	// }

	lastStmt, ok := n.Function.Body.List[len(n.Function.Body.List)-1].Stmt.(*ast.ReturnStatement)
	if !ok {
		return
	}

	_, ok = lastStmt.Argument.Expr.(*ast.CallExpression)
	if !ok {
		return
	}

	v.strArrays[n.Function.Name.ToId()] = initializer
}

func (v *StringReplacerVisitor) VisitCallExpression(n *ast.CallExpression) {
	n.VisitChildrenWith(v)

	if len(n.ArgumentList) != 1 {
		return
	}

	arg, ok := n.ArgumentList[0].Expr.(*ast.Identifier)
	if !ok {
		return
	}

	callee, ok := n.Callee.Expr.(*ast.FunctionLiteral)
	if !ok {
		return
	}

	if len(callee.Body.List) < 2 || callee.Name.Name != "" {
		return
	}

	varDeclaration, ok := callee.Body.List[0].Stmt.(*ast.VariableDeclaration)
	if !ok || len(varDeclaration.List) < 2 {
		return
	}

	forStmt, ok := callee.Body.List[len(callee.Body.List)-1].Stmt.(*ast.ForStatement)
	if !ok {
		return
	}

	tryStmt, ok := forStmt.Body.Stmt.(*ast.TryStatement)
	if !ok || len(tryStmt.Body.List) == 0 {
		return
	}

	ifStmt, ok := tryStmt.Body.List[0].Stmt.(*ast.IfStatement)
	if !ok {
		return
	}

	for _, decoder := range v.decoders {
		if decoder.strArrayFunctionId == arg.ToId() {
			decoder.shiftIfStmt = ifStmt
			return
		}
	}

}

func (v *StringReplacerVisitor) VisitExpression(n *ast.Expression) {
	n.VisitChildrenWith(v)

	callExpr, ok := n.Expr.(*ast.CallExpression)
	if !ok || len(callExpr.ArgumentList) == 0 {
		return
	}

	arg, ok := callExpr.ArgumentList[0].Expr.(*ast.NumberLiteral)
	if !ok {
		return
	}

	callee, ok := callExpr.Callee.Expr.(*ast.Identifier)
	if !ok {
		return
	}

	if callee.ToId() == v.mainDecoderFunctionId {
		n.Expr = &ast.StringLiteral{Value: v.strDecoders[callee.ToId()].Get(int(arg.Value))}
		return
	}

	if decoder, ok := v.strDecoders[callee.ToId()]; ok {
		n.Expr = &ast.StringLiteral{Value: decoder.Get(int(arg.Value))}
	}

}
