// tiny_compiler: A compiler optimisation of your own (one possible solution)

package tinycompiler

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"strconv"
	"strings"
)

// Fold computes all parts of an expression that consist only of whole numbers,
// with + - * and /. It keeps everything else, also a division by zero.
// Parentheses around a single number disappear.
func Fold(src string) (string, error) {
	e, err := parser.ParseExpr(src)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	if err := printer.Fprint(&sb, token.NewFileSet(), fold(e)); err != nil {
		return "", err
	}
	return sb.String(), nil
}

func fold(e ast.Expr) ast.Expr {
	switch e := e.(type) {
	case *ast.ParenExpr:
		e.X = fold(e.X)
		if _, ok := number(e.X); ok {
			return e.X
		}
	case *ast.CallExpr:
		for i := range e.Args {
			e.Args[i] = fold(e.Args[i])
		}
	case *ast.BinaryExpr:
		e.X, e.Y = fold(e.X), fold(e.Y)
		a, okA := number(e.X)
		b, okB := number(e.Y)
		if !okA || !okB {
			return e
		}
		switch e.Op {
		case token.ADD:
			return literal(a + b)
		case token.SUB:
			return literal(a - b)
		case token.MUL:
			return literal(a * b)
		case token.QUO:
			if b != 0 {
				return literal(a / b)
			}
		}
	}
	return e
}

func number(e ast.Expr) (int, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	n, err := strconv.Atoi(lit.Value)
	return n, err == nil
}

func literal(n int) ast.Expr { return &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(n)} }
