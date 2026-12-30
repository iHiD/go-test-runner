// Package linetrace makes a student's program report each line as it runs,
// and each change a line makes to a variable.
package linetrace

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

//go:embed tracer/tracer.go
var tracerSource string

// Tracer returns the code that receives the inserted calls, as a file of the named package.
func Tracer(pkg string) []byte {
	return []byte(strings.Replace(tracerSource, "package tracer", "package "+pkg, 1))
}

// Rewrite inserts a call to the tracer before each statement in src, and returns the new
// code and its package's name. Each call goes on the same line as its statement, so every
// line keeps its number:
//
//	maze.Move()
//
// becomes
//
//	worldsTrace.Line(6, "steps", steps); maze.Move()
//
// A call names every local variable in scope, so the tracer can see which of them changed.
// Naming a variable counts as using it, so the copy builds where a variable is declared and
// not used, and the caller must check for that. Each print to stdout is also told its line.
func Rewrite(src []byte) ([]byte, string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, "", err
	}

	r := &rewriter{file: fset.File(file.Pos())}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			if decl.Body != nil {
				r.function(decl.Recv, decl.Type, decl.Body, nil)
			}
		case *ast.GenDecl:
			r.exprs(decl, nil)
		}
	}
	r.prints(file)

	sort.SliceStable(r.inserts, func(i, j int) bool { return r.inserts[i].offset < r.inserts[j].offset })
	var out strings.Builder
	last := 0
	for _, insert := range r.inserts {
		out.Write(src[last:insert.offset])
		out.WriteString(insert.text)
		last = insert.offset + insert.replaces
	}
	out.Write(src[last:])
	return []byte(out.String()), file.Name.Name, nil
}

// prints makes each print to stdout in the file tell the tracer its line. A print
// gets the line of its statement, which is the line the tracer has just started:
//
//	fmt.Println(x)              becomes  fmt.Fprintln(worldsTraceStdout(12), x)
//	fmt.Fprintln(os.Stdout, x)  becomes  fmt.Fprintln(worldsTraceWriter(12, os.Stdout), x)
//
// Every line keeps its number, and fmt stays in use, so the file still compiles as it did.
// It runs after the statements are instrumented, so with a dot import, Fprintln goes
// after the tracer's call at the start of the statement.
func (r *rewriter) prints(file *ast.File) {
	name, dot := fmtName(file)
	if name == "" && !dot {
		return
	}
	ast.Walk(printVisitor{r: r, fmt: name, dot: dot}, file)
}

// fmtName returns the name the file imports fmt as, or whether it imports it with a dot.
func fmtName(file *ast.File) (string, bool) {
	for _, imp := range file.Imports {
		if imp.Path.Value != `"fmt"` {
			continue
		}
		if imp.Name == nil {
			return "fmt", false
		}
		switch imp.Name.Name {
		case ".":
			return "", true
		case "_":
			return "", false
		}
		return imp.Name.Name, false
	}
	return "", false
}

type printVisitor struct {
	r    *rewriter
	fmt  string
	dot  bool
	line int
}

func (v printVisitor) Visit(node ast.Node) ast.Visitor {
	switch node := node.(type) {
	case *ast.BlockStmt, *ast.LabeledStmt:
	case ast.Stmt:
		v.line = v.r.line(node.Pos())
	case *ast.CallExpr:
		v.print(node)
	}
	return v
}

func (v printVisitor) print(call *ast.CallExpr) {
	var name *ast.Ident
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		if pkg, ok := fun.X.(*ast.Ident); ok && v.fmt != "" && pkg.Name == v.fmt {
			name = fun.Sel
		}
	case *ast.Ident:
		if v.dot {
			name = fun
		}
	}
	if name == nil {
		return
	}
	line := v.line
	if line == 0 {
		line = v.r.line(call.Pos())
	}
	switch name.Name {
	case "Print", "Printf", "Println":
		v.r.replace(name.Pos(), 1, "Fp")
		v.r.insert(call.Lparen+1, fmt.Sprintf("worldsTraceStdout(%d), ", line))
	case "Fprint", "Fprintf", "Fprintln":
		if len(call.Args) > 0 {
			v.r.insert(call.Args[0].Pos(), fmt.Sprintf("worldsTraceWriter(%d, ", line))
			v.r.insert(call.Args[0].End(), ")")
		}
	}
}

type rewriter struct {
	file    *token.File
	inserts []insertion
}

// An insertion that replaces text replaces it on one line, so every line keeps its number.
type insertion struct {
	offset   int
	text     string
	replaces int
}

type variable struct {
	name     string
	captured bool
}

func (r *rewriter) insert(pos token.Pos, text string) {
	r.inserts = append(r.inserts, insertion{offset: r.file.Offset(pos), text: text})
}

func (r *rewriter) replace(pos token.Pos, length int, text string) {
	r.inserts = append(r.inserts, insertion{offset: r.file.Offset(pos), text: text, replaces: length})
}

func (r *rewriter) line(pos token.Pos) int {
	return r.file.Line(pos)
}

// call returns the code that calls the tracer's method, naming every variable.
func call(method string, line int, vars []variable) string {
	args := []string{}
	if line > 0 {
		args = append(args, fmt.Sprint(line))
	}
	for _, v := range vars {
		name := v.name
		if v.captured {
			name = "^" + name
		}
		args = append(args, fmt.Sprintf("%q, %s", name, v.name))
	}
	return "worldsTrace." + method + "(" + strings.Join(args, ", ") + ")"
}

// function instruments one function. outer holds the variables of the functions around a function literal.
func (r *rewriter) function(recv *ast.FieldList, typ *ast.FuncType, body *ast.BlockStmt, outer []variable) {
	if len(body.List) == 0 {
		return
	}
	vars := []variable{}
	for _, v := range outer {
		vars = append(vars, variable{name: v.name, captured: true})
	}
	for _, fields := range []*ast.FieldList{recv, typ.Params, typ.Results} {
		vars = declareFields(vars, fields)
	}

	r.insert(body.Lbrace+1, " worldsTrace := worldsTraceEnter();")
	end := r.stmts(body.List, vars)
	// A function with results ends in a return, and code after it would not compile.
	if typ.Results == nil || len(typ.Results.List) == 0 {
		r.flush(body, end)
	}
}

func (r *rewriter) stmts(list []ast.Stmt, vars []variable) []variable {
	for _, stmt := range list {
		if _, empty := stmt.(*ast.EmptyStmt); empty {
			continue
		}
		r.insert(markPos(stmt), call("Line", r.line(unlabel(stmt).Pos()), vars)+"; ")
		r.stmt(stmt, vars)
		vars = declare(vars, stmt)
	}
	return vars
}

// A goto jumps to its label, so the call goes after the label. A break or continue
// names a loop, a switch or a select by its label, so the call goes before those labels.
func markPos(stmt ast.Stmt) token.Pos {
	labeled, ok := stmt.(*ast.LabeledStmt)
	if !ok {
		return stmt.Pos()
	}
	switch labeled.Stmt.(type) {
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		return stmt.Pos()
	}
	return markPos(labeled.Stmt)
}

func unlabel(stmt ast.Stmt) ast.Stmt {
	if labeled, ok := stmt.(*ast.LabeledStmt); ok {
		return unlabel(labeled.Stmt)
	}
	return stmt
}

func (r *rewriter) stmt(stmt ast.Stmt, vars []variable) {
	switch stmt := stmt.(type) {
	case *ast.BlockStmt:
		r.stmts(stmt.List, vars)
	case *ast.LabeledStmt:
		r.stmt(stmt.Stmt, vars)
	case *ast.IfStmt:
		r.ifStmt(stmt, vars, false)
	case *ast.ForStmt:
		r.exprs(stmt.Init, vars)
		inner := declare(vars, stmt.Init)
		r.exprs(stmt.Cond, inner)
		r.exprs(stmt.Post, inner)
		if stmt.Cond != nil {
			r.wrapCond(stmt.Cond, call("Loop", r.line(stmt.Pos()), inner))
		} else {
			r.insert(stmt.Body.Lbrace+1, " "+call("Loop", r.line(stmt.Pos()), inner)+";")
		}
		r.loopBody(stmt.Body, inner)
	case *ast.RangeStmt:
		r.exprs(stmt.X, vars)
		inner := vars
		if stmt.Tok == token.DEFINE {
			inner = declareExprs(inner, stmt.Key, stmt.Value)
		}
		r.insert(stmt.Body.Lbrace+1, " "+call("Loop", r.line(stmt.Pos()), inner)+";")
		r.loopBody(stmt.Body, inner)
	case *ast.SwitchStmt:
		r.exprs(stmt.Init, vars)
		inner := declare(vars, stmt.Init)
		r.exprs(stmt.Tag, inner)
		for _, clause := range stmt.Body.List {
			clause := clause.(*ast.CaseClause)
			for _, expr := range clause.List {
				r.exprs(expr, inner)
			}
			r.stmts(clause.Body, inner)
		}
	case *ast.TypeSwitchStmt:
		r.exprs(stmt.Init, vars)
		inner := declare(vars, stmt.Init)
		r.exprs(stmt.Assign, inner)
		clauseVars := declare(inner, stmt.Assign)
		for _, clause := range stmt.Body.List {
			r.stmts(clause.(*ast.CaseClause).Body, clauseVars)
		}
	case *ast.SelectStmt:
		for _, clause := range stmt.Body.List {
			clause := clause.(*ast.CommClause)
			r.exprs(clause.Comm, vars)
			r.stmts(clause.Body, declare(vars, clause.Comm))
		}
	default:
		r.exprs(stmt, vars)
	}
}

// An else if has no statement of its own to put a call before, so the call goes in its condition.
func (r *rewriter) ifStmt(stmt *ast.IfStmt, vars []variable, chained bool) {
	r.exprs(stmt.Init, vars)
	inner := declare(vars, stmt.Init)
	r.exprs(stmt.Cond, inner)
	if chained {
		r.wrapCond(stmt.Cond, call("Line", r.line(stmt.Pos()), inner))
	}
	r.stmts(stmt.Body.List, inner)
	switch otherwise := stmt.Else.(type) {
	case *ast.BlockStmt:
		r.stmts(otherwise.List, inner)
	case *ast.IfStmt:
		r.ifStmt(otherwise, inner, true)
	}
}

func (r *rewriter) wrapCond(cond ast.Expr, call string) {
	r.insert(cond.Pos(), call+" && (")
	r.insert(cond.End(), ")")
}

// The call at the end of a loop's body sends the changes made by its last line before the loop goes round.
func (r *rewriter) loopBody(body *ast.BlockStmt, vars []variable) {
	r.flush(body, r.stmts(body.List, vars))
}

// The call goes on the line of the block's last statement. On the line of the closing
// brace, it could become the line a stopped program was on.
func (r *rewriter) flush(body *ast.BlockStmt, vars []variable) {
	if len(body.List) == 0 {
		return
	}
	r.insert(body.List[len(body.List)-1].End(), "; "+call("Flush", 0, vars))
}

// exprs instruments each function literal in node.
func (r *rewriter) exprs(node ast.Node, vars []variable) {
	if node == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			r.function(nil, lit.Type, lit.Body, vars)
			return false
		}
		return true
	})
}

// declare returns vars with the variables that stmt declares. A local type or
// constant hides a variable of the same name, so it is taken out of vars.
func declare(vars []variable, stmt ast.Stmt) []variable {
	switch stmt := stmt.(type) {
	case *ast.AssignStmt:
		if stmt.Tok == token.DEFINE {
			return declareExprs(vars, stmt.Lhs...)
		}
	case *ast.LabeledStmt:
		return declare(vars, stmt.Stmt)
	case *ast.DeclStmt:
		decl, ok := stmt.Decl.(*ast.GenDecl)
		if !ok {
			return vars
		}
		for _, spec := range decl.Specs {
			switch spec := spec.(type) {
			case *ast.ValueSpec:
				for _, name := range spec.Names {
					if decl.Tok == token.VAR {
						vars = add(vars, name.Name)
					} else {
						vars = hide(vars, name.Name)
					}
				}
			case *ast.TypeSpec:
				vars = hide(vars, spec.Name.Name)
			}
		}
	}
	return vars
}

func declareExprs(vars []variable, exprs ...ast.Expr) []variable {
	for _, expr := range exprs {
		if ident, ok := expr.(*ast.Ident); ok {
			vars = add(vars, ident.Name)
		}
	}
	return vars
}

func declareFields(vars []variable, fields *ast.FieldList) []variable {
	if fields == nil {
		return vars
	}
	for _, field := range fields.List {
		for _, name := range field.Names {
			vars = add(vars, name.Name)
		}
	}
	return vars
}

// add returns a new list, because the list it is given is still in use by the enclosing scope.
func add(vars []variable, name string) []variable {
	if name == "_" {
		return vars
	}
	return append(hide(vars, name), variable{name: name})
}

func hide(vars []variable, name string) []variable {
	kept := make([]variable, 0, len(vars)+1)
	for _, v := range vars {
		if v.name != name {
			kept = append(kept, v)
		}
	}
	return kept
}
