package parser

import (
	"fmt"
	"strconv"
	"strings"
)

// PrintProgram converts a full program back to formatted Newtalk source text.
func PrintProgram(prog *Program) string {
	var b strings.Builder
	for i, decl := range prog.Decls {
		writeDecl(&b, decl, 0)
		if i < len(prog.Decls)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// PrintExpr converts an expression AST node back to Newtalk source text.
func PrintExpr(expr Expr) string {
	var b strings.Builder
	writeExpr(&b, expr)
	return b.String()
}

// PrintStmt converts a statement AST node back to Newtalk source text.
func PrintStmt(stmt Stmt) string {
	var b strings.Builder
	writeStmt(&b, stmt, 0)
	return b.String()
}

// PrintDecl converts a declaration AST node back to Newtalk source text.
func PrintDecl(decl Decl) string {
	var b strings.Builder
	writeDecl(&b, decl, 0)
	return b.String()
}

// PrintMethodDecl converts a method declaration back to Newtalk source text.
func PrintMethodDecl(md *MethodDecl) string {
	var b strings.Builder
	writeMethodDecl(&b, md, 0)
	return b.String()
}

// PrintBlockLit converts a block literal back to Newtalk source text.
func PrintBlockLit(bl *BlockLit) string {
	var b strings.Builder
	writeExpr(&b, bl)
	return b.String()
}

// ---------------------------------------------------------------------------
// Expression writers
// ---------------------------------------------------------------------------

func writeExpr(b *strings.Builder, expr Expr) {
	switch e := expr.(type) {
	case *IntLit:
		b.WriteString(fmt.Sprintf("%d", e.Value))

	case *FloatLit:
		b.WriteString(strconv.FormatFloat(e.Value, 'f', -1, 64))

	case *StringLit:
		b.WriteByte('"')
		writeEscapedString(b, e.Value)
		b.WriteByte('"')

	case *BoolLit:
		if e.Value {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}

	case *NilLit:
		b.WriteString("nil")

	case *SymbolLit:
		b.WriteByte(':')
		b.WriteString(e.Name)

	case *Ident:
		b.WriteString(e.Name)

	case *SelfExpr:
		b.WriteString("self")

	case *ParenExpr:
		b.WriteByte('(')
		writeExpr(b, e.Inner)
		b.WriteByte(')')

	case *UnaryExpr:
		b.WriteString(e.Op)
		writeExpr(b, e.Operand)

	case *BinaryExpr:
		writeExpr(b, e.Left)
		b.WriteByte(' ')
		b.WriteString(e.Op)
		b.WriteByte(' ')
		writeExpr(b, e.Right)

	case *MessageSend:
		writeMessageSend(b, e)

	case *CascadeExpr:
		writeCascadeExpr(b, e)

	case *BlockLit:
		writeBlockLit(b, e)

	case *ArrayLit:
		b.WriteByte('[')
		for i, el := range e.Elements {
			if i > 0 {
				b.WriteString(", ")
			}
			writeExpr(b, el)
		}
		b.WriteByte(']')

	case *DictLit:
		b.WriteString("#{")
		for i, entry := range e.Entries {
			if i > 0 {
				b.WriteString(", ")
			}
			writeExpr(b, entry.Key)
			b.WriteString(": ")
			writeExpr(b, entry.Value)
		}
		b.WriteByte('}')

	case *RangeLit:
		writeExpr(b, e.Start)
		b.WriteString("..")
		writeExpr(b, e.End)

	case *MatchExpr:
		writeMatchExpr(b, e, 0)

	case *InterpolatedString:
		writeInterpolatedString(b, e)

	case *SpawnExpr:
		b.WriteString("spawn ")
		writeExpr(b, e.Value)

	case *AwaitExpr:
		b.WriteString("await ")
		writeExpr(b, e.Value)

	case *PipeExpr:
		writeExpr(b, e.Left)
		b.WriteString(" |> ")
		writeExpr(b, e.Right)

	default:
		b.WriteString(fmt.Sprintf("/* unknown expr %T */", expr))
	}
}

func writeMessageSend(b *strings.Builder, ms *MessageSend) {
	// Subscript syntax: receiver[arg] when selector is "at" with exactly 1 arg
	if ms.Receiver != nil && ms.Selector == "at" && len(ms.Args) == 1 && len(ms.Labels) == 0 {
		writeExpr(b, ms.Receiver)
		b.WriteByte('[')
		writeExpr(b, ms.Args[0])
		b.WriteByte(']')
		return
	}

	// Determine the base selector name and any keyword labels from the selector string.
	baseName, labels := parseSelector(ms.Selector)

	if ms.Receiver != nil {
		writeExpr(b, ms.Receiver)
		if ms.NilSafe {
			b.WriteString("?.")
		} else {
			b.WriteByte('.')
		}
		b.WriteString(baseName)
		if len(ms.Args) > 0 {
			b.WriteByte('(')
			writeCallArgs(b, ms.Args, labels)
			b.WriteByte(')')
		}
	} else {
		// Free function call: func(args)
		b.WriteString(baseName)
		b.WriteByte('(')
		if len(ms.Args) > 0 {
			writeCallArgs(b, ms.Args, labels)
		}
		b.WriteByte(')')
	}
}

func writeCascadeExpr(b *strings.Builder, cascade *CascadeExpr) {
	if len(cascade.Messages) == 0 {
		writeExpr(b, cascade.Receiver)
		return
	}

	writeExpr(b, cascade.Receiver)
	writeCascadeMessage(b, &cascade.Messages[0], true)
	for i := 1; i < len(cascade.Messages); i++ {
		b.WriteString("; ")
		writeCascadeMessage(b, &cascade.Messages[i], false)
	}
}

func writeCascadeMessage(b *strings.Builder, ms *MessageSend, first bool) {
	if ms.Selector == "at" && len(ms.Args) == 1 && len(ms.Labels) == 0 {
		b.WriteByte('[')
		writeExpr(b, ms.Args[0])
		b.WriteByte(']')
		return
	}

	baseName, labels := parseSelector(ms.Selector)
	if first {
		if ms.NilSafe {
			b.WriteString("?.")
		} else {
			b.WriteByte('.')
		}
	}
	b.WriteString(baseName)
	if len(ms.Args) > 0 || ms.HasParens {
		b.WriteByte('(')
		if len(ms.Args) > 0 {
			writeCallArgs(b, ms.Args, labels)
		}
		b.WriteByte(')')
	}
}

// parseSelector splits a keyword selector like "at:default:" into the base name
// and a list of labels for each argument. The first segment is always the base
// method name with an implicit empty label for the first arg. Additional colon-
// delimited segments become explicit labels for subsequent args.
//
// Examples:
//
//	"foo"          -> ("foo", nil)
//	"foo:"         -> ("foo", [""])
//	"at:default:"  -> ("at", ["", "default"])
func parseSelector(sel string) (string, []string) {
	if !strings.Contains(sel, ":") {
		return sel, nil
	}

	parts := strings.Split(sel, ":")
	// Split on ":" gives trailing empty string: "at:default:" -> ["at","default",""]
	// Drop the trailing empty element.
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}

	if len(parts) == 0 {
		return sel, nil
	}

	baseName := parts[0]
	labels := make([]string, len(parts))
	labels[0] = "" // first arg is always positional (label is the method name itself)
	for i := 1; i < len(parts); i++ {
		labels[i] = parts[i]
	}

	return baseName, labels
}

func writeCallArgs(b *strings.Builder, args []Expr, labels []string) {
	for i, arg := range args {
		if i > 0 {
			b.WriteString(", ")
		}
		if i < len(labels) && labels[i] != "" {
			b.WriteString(labels[i])
			b.WriteString(": ")
		}
		writeExpr(b, arg)
	}
}

func writeBlockLit(b *strings.Builder, bl *BlockLit) {
	b.WriteByte('(')
	for i, p := range bl.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(p)
	}
	b.WriteString(") => { ")
	for i, s := range bl.Body {
		if i > 0 {
			b.WriteByte(' ')
		}
		writeStmt(b, s, 0)
	}
	if len(bl.Body) > 0 {
		b.WriteByte(' ')
	}
	b.WriteByte('}')
}

func writeMatchExpr(b *strings.Builder, me *MatchExpr, indent int) {
	b.WriteString("match (")
	writeExpr(b, me.Subject)
	b.WriteString(") { ")

	for i, mc := range me.Cases {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString("case ")
		if mc.Binding != "" {
			b.WriteString("let ")
			b.WriteString(mc.Binding)
			if mc.BindingType != "" {
				b.WriteString(": ")
				b.WriteString(mc.BindingType)
			}
		} else {
			writeExpr(b, mc.Pattern)
		}
		b.WriteString(" => { ")
		writeStmtList(b, mc.Body, indent)
		b.WriteString(" }")
	}

	if len(me.ElseBody) > 0 {
		b.WriteString(" else => { ")
		writeStmtList(b, me.ElseBody, indent)
		b.WriteString(" }")
	}

	b.WriteString(" }")
}

func writeInterpolatedString(b *strings.Builder, is *InterpolatedString) {
	b.WriteByte('"')
	for i, part := range is.Parts {
		if sl, ok := part.(*StringLit); ok {
			writeEscapedStringInterp(b, sl.Value)
		} else {
			// Even-indexed parts are string segments, odd-indexed are interpolated exprs.
			// But the layout is: StringLit, Expr, StringLit, Expr, ..., StringLit.
			// Non-StringLit parts are interpolation expressions.
			_ = i
			b.WriteString("#{")
			writeExpr(b, part)
			b.WriteByte('}')
		}
	}
	b.WriteByte('"')
}

// writeEscapedString writes a string value with escape sequences restored,
// suitable for a plain (non-interpolated) string literal.
func writeEscapedString(b *strings.Builder, s string) {
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\000':
			b.WriteString(`\0`)
		case '#':
			// In a plain string, # followed by { would start interpolation.
			// Escape # to be safe.
			b.WriteString(`\#`)
		default:
			b.WriteRune(r)
		}
	}
}

// writeEscapedStringInterp writes a string segment inside an interpolated string.
// Same escaping as writeEscapedString.
func writeEscapedStringInterp(b *strings.Builder, s string) {
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\000':
			b.WriteString(`\0`)
		case '#':
			b.WriteString(`\#`)
		default:
			b.WriteRune(r)
		}
	}
}

// ---------------------------------------------------------------------------
// Statement writers
// ---------------------------------------------------------------------------

func writeStmt(b *strings.Builder, stmt Stmt, indent int) {
	switch s := stmt.(type) {
	case *ExprStmt:
		writeExpr(b, s.Expr)

	case *ReturnStmt:
		b.WriteString("return")
		if s.Value != nil {
			b.WriteByte(' ')
			writeExpr(b, s.Value)
		}

	case *AssignStmt:
		writeExpr(b, s.Target)
		b.WriteString(" = ")
		writeExpr(b, s.Value)

	case *IfStmt:
		writeIfStmt(b, s, indent)

	case *WhileStmt:
		b.WriteString("while (")
		writeExpr(b, s.Condition)
		b.WriteString(") { ")
		writeStmtList(b, s.Body, indent)
		b.WriteString(" }")

	case *ForStmt:
		b.WriteString("for (")
		b.WriteString(s.VarName)
		b.WriteString(" in ")
		writeExpr(b, s.Collection)
		b.WriteString(") { ")
		writeStmtList(b, s.Body, indent)
		b.WriteString(" }")

	case *ThrowStmt:
		b.WriteString("throw ")
		writeExpr(b, s.Value)

	case *TryStmt:
		writeTryStmt(b, s, indent)

	// LetDecl and VarDecl implement Stmt, so handle them here too.
	case *LetDecl:
		writeLetDecl(b, s)

	case *VarDecl:
		writeVarDecl(b, s)

	default:
		b.WriteString(fmt.Sprintf("/* unknown stmt %T */", stmt))
	}
}

func writeIfStmt(b *strings.Builder, s *IfStmt, indent int) {
	b.WriteString("if (")
	writeExpr(b, s.Condition)
	b.WriteString(") { ")
	writeStmtList(b, s.Then, indent)
	b.WriteString(" }")
	if len(s.Else) > 0 {
		// Check for else-if chain: single IfStmt in the else branch.
		if len(s.Else) == 1 {
			if nested, ok := s.Else[0].(*IfStmt); ok {
				b.WriteString(" else ")
				writeIfStmt(b, nested, indent)
				return
			}
		}
		b.WriteString(" else { ")
		writeStmtList(b, s.Else, indent)
		b.WriteString(" }")
	}
}

func writeTryStmt(b *strings.Builder, s *TryStmt, indent int) {
	b.WriteString("try { ")
	writeStmtList(b, s.Body, indent)
	b.WriteString(" } catch (")
	b.WriteString(s.CatchName)
	b.WriteString(") { ")
	writeStmtList(b, s.CatchBody, indent)
	b.WriteString(" }")
	if len(s.FinalBody) > 0 {
		b.WriteString(" finally { ")
		writeStmtList(b, s.FinalBody, indent)
		b.WriteString(" }")
	}
}

func writeStmtList(b *strings.Builder, stmts []Stmt, indent int) {
	for i, s := range stmts {
		if i > 0 {
			b.WriteByte(' ')
		}
		writeStmt(b, s, indent)
	}
}

// ---------------------------------------------------------------------------
// Declaration writers
// ---------------------------------------------------------------------------

func writeDecl(b *strings.Builder, decl Decl, indent int) {
	switch d := decl.(type) {
	case *LetDecl:
		writeLetDecl(b, d)

	case *VarDecl:
		writeVarDecl(b, d)

	case *MethodDecl:
		writeMethodDecl(b, d, indent)

	case *ClassDecl:
		writeClassDecl(b, d, indent)

	case *TraitDecl:
		writeTraitDecl(b, d, indent)

	case *ProtocolDecl:
		writeProtocolDecl(b, d, indent)

	case *ModuleDecl:
		writeModuleDecl(b, d, indent)

	case *ActorDecl:
		writeActorDecl(b, d, indent)

	case *ImportDecl:
		b.WriteString("import ")
		b.WriteString(d.Path)

	case *RequireDecl:
		b.WriteString("require \"")
		writeEscapedString(b, d.Path)
		b.WriteByte('"')

	case *ExportDecl:
		b.WriteString("export ")
		writeDecl(b, d.Inner, indent)

	case *StmtDecl:
		writeStmt(b, d.Stmt, indent)

	default:
		b.WriteString(fmt.Sprintf("/* unknown decl %T */", decl))
	}
}

func writeLetDecl(b *strings.Builder, d *LetDecl) {
	b.WriteString("let ")
	b.WriteString(d.Name)
	if d.TypeAnno != "" {
		b.WriteString(": ")
		b.WriteString(d.TypeAnno)
	}
	b.WriteString(" = ")
	writeExpr(b, d.Value)
}

func writeVarDecl(b *strings.Builder, d *VarDecl) {
	b.WriteString("var ")
	b.WriteString(d.Name)
	if d.TypeAnno != "" {
		b.WriteString(": ")
		b.WriteString(d.TypeAnno)
	}
	if d.Value != nil {
		b.WriteString(" = ")
		writeExpr(b, d.Value)
	}
}

func writeMethodDecl(b *strings.Builder, md *MethodDecl, indent int) {
	if md.IsClassFunc {
		b.WriteString("class ")
	}
	b.WriteString("func ")

	baseName, paramLabels := parseSelector(md.Selector)
	b.WriteString(baseName)

	if len(md.Params) > 0 || paramLabels == nil {
		b.WriteByte('(')
		for i, p := range md.Params {
			if i > 0 {
				b.WriteString(", ")
			}
			// If the parameter has a label that differs from the base selector
			// context, emit "label: Type" form.
			if p.Label != "" {
				b.WriteString(p.Label)
				b.WriteByte(':')
				if p.TypeAnno != "" {
					b.WriteByte(' ')
					b.WriteString(p.TypeAnno)
				}
			} else {
				b.WriteString(p.Name)
				if p.TypeAnno != "" {
					b.WriteString(": ")
					b.WriteString(p.TypeAnno)
				}
			}
			if p.Default != nil {
				b.WriteString(" = ")
				writeExpr(b, p.Default)
			}
		}
		b.WriteByte(')')
	}

	if md.ReturnType != "" {
		b.WriteString(" -> ")
		b.WriteString(md.ReturnType)
	}

	b.WriteString(" { ")
	if len(md.Body) > 0 {
		writeStmtList(b, md.Body, indent)
		b.WriteString(" ")
	}
	b.WriteString("}")
}

func writeClassDecl(b *strings.Builder, d *ClassDecl, indent int) {
	b.WriteString("class ")
	b.WriteString(d.Name)
	if d.Superclass != "" {
		b.WriteString(" : ")
		b.WriteString(d.Superclass)
		for _, t := range d.Traits {
			b.WriteString(" + ")
			b.WriteString(t)
		}
	} else if len(d.Traits) > 0 {
		b.WriteString(" : ")
		b.WriteString(strings.Join(d.Traits, " + "))
	}
	if len(d.Protocols) > 0 {
		b.WriteString(" implements ")
		b.WriteString(strings.Join(d.Protocols, " + "))
	}
	b.WriteString(" { ")

	for i, iv := range d.InstanceVars {
		if i > 0 {
			b.WriteByte(' ')
		}
		if iv.Mutable {
			b.WriteString("var ")
		} else {
			b.WriteString("let ")
		}
		b.WriteString(iv.Name)
		if iv.TypeAnno != "" {
			b.WriteString(": ")
			b.WriteString(iv.TypeAnno)
		}
	}

	for i, m := range d.Methods {
		if i > 0 || len(d.InstanceVars) > 0 {
			b.WriteByte(' ')
		}
		writeMethodDecl(b, &m, indent)
	}

	b.WriteString(" }")
}

func writeTraitDecl(b *strings.Builder, d *TraitDecl, indent int) {
	b.WriteString("trait ")
	b.WriteString(d.Name)
	b.WriteString(" { ")

	for i, m := range d.RequiredMethods {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString("require ")
		writeMethodDecl(b, &m, indent)
	}

	for i, m := range d.ProvidedMethods {
		if i > 0 || len(d.RequiredMethods) > 0 {
			b.WriteByte(' ')
		}
		writeMethodDecl(b, &m, indent)
	}

	b.WriteString(" }")
}

func writeProtocolDecl(b *strings.Builder, d *ProtocolDecl, indent int) {
	b.WriteString("protocol ")
	b.WriteString(d.Name)
	if len(d.Protocols) > 0 {
		b.WriteString(" : ")
		b.WriteString(strings.Join(d.Protocols, " + "))
	}
	b.WriteString(" { ")

	for i, m := range d.Methods {
		if i > 0 {
			b.WriteByte(' ')
		}
		writeMethodDecl(b, &m, indent)
	}

	b.WriteString(" }")
}

func writeModuleDecl(b *strings.Builder, d *ModuleDecl, indent int) {
	b.WriteString("module ")
	b.WriteString(d.Name)
	b.WriteString(" { ")

	for i, decl := range d.Decls {
		if i > 0 {
			b.WriteByte(' ')
		}
		writeDecl(b, decl, indent)
	}

	b.WriteString(" }")
}

func writeActorDecl(b *strings.Builder, d *ActorDecl, indent int) {
	b.WriteString("actor ")
	b.WriteString(d.Name)
	b.WriteString(" { ")

	for i, av := range d.InstanceVars {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString("var ")
		b.WriteString(av.Name)
		if av.TypeAnno != "" {
			b.WriteString(": ")
			b.WriteString(av.TypeAnno)
		}
		if av.Value != nil {
			b.WriteString(" = ")
			writeExpr(b, av.Value)
		}
	}

	for i, m := range d.Methods {
		if i > 0 || len(d.InstanceVars) > 0 {
			b.WriteByte(' ')
		}
		writeMethodDecl(b, &m, indent)
	}

	b.WriteString(" }")
}
