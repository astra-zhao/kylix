// expr.go — LLVM IR code generation for Kylix expressions.
package llvmgen

import (
	"fmt"
	"strconv"
	"strings"

	"kylix/ast"
)

// LLVMType maps a Kylix type name to its LLVM IR type.
func LLVMType(typeName string) string {
	switch strings.ToLower(typeName) {
	case "integer", "int64", "int":
		return "i64"
	case "boolean", "bool":
		return "i1"
	case "real", "double", "float":
		return "double"
	case "string":
		return "ptr" // pointer to i8 (null-terminated)
	case "char":
		return "i8"
	case "variant":
		// v0.5.0: a Variant storage slot holds a pointer to a boxed
		// {i32 tag, i64 payload} value. The "variant" pseudo-type (returned
		// by emitExpr for Variant *values*) is handled in emitInfix/WriteLn,
		// not via LLVMType.
		return "ptr"
	case "trequest", "tresponse", "bootrequest", "bootresponse":
		// v0.6.1: KylixBoot request/response framework types — opaque handles.
		return "ptr"
	case "error":
		// v0.7.0 P0b: builtin error type — a nullable message string. nil is
		// the success value; error('msg') lowers to the message string ptr.
		return "ptr"
	default:
		return "i64" // fallback
	}
}

// typeExprName extracts the string name from an AST type expression.
// ast.Identifier.Value is the authoritative type name; TokenLiteral() may return
// the wrong token (e.g. ";") depending on parser position.
func typeExprName(expr ast.Expression) string {
	if expr == nil {
		return ""
	}
	if ident, ok := expr.(*ast.Identifier); ok {
		return ident.Value
	}
	// Fallback for other expression types
	return expr.TokenLiteral()
}

// llvmTypeOfExpr maps a Kylix AST type expression to its LLVM IR type.
// v0.5.4: handles array of T (dynamic slice {ptr,i64,i64} / static [N x elem]),
// map[K]V (htab handle → ptr), and class types (ptr) directly from the AST.
// This supersedes the LLVMType(typeExprName(...)) pattern, which collapsed
// `array of T` and class types to the i64 fallback (the root cause of the
// "variable progs is not an array" bootstrap error and class-param i64 bugs).
func (g *Generator) llvmTypeOfExpr(expr ast.Expression) string {
	if expr == nil {
		return "i64"
	}
	switch t := expr.(type) {
	case *ast.ArrayType:
		if t.Dynamic {
			return "{ ptr, i64, i64 }"
		}
		size := int64(1)
		if t.Size != nil {
			size = evalConstInt(t.Size)
		}
		return fmt.Sprintf("[%d x %s]", size, g.llvmTypeOfExpr(t.ElementType))
	case *ast.MapType:
		return "ptr" // htab handle
	case *ast.Identifier:
		if _, ok := g.classes[t.Value]; ok {
			return "ptr"
		}
		if bootOpaqueTypes[t.Value] {
			return "ptr" // TRequest/TResponse/Boot* opaque handles (v0.6.1)
		}
		return LLVMType(t.Value)
	}
	return LLVMType(typeExprName(expr))
}

// emitExpr generates code for an expression, returning the SSA register holding the result.
// Returns ("", type, error).
func (g *Generator) emitExpr(node ast.Expression) (reg string, llvmType string, err error) {
	// v0.4.6: record the source position so IR emitted for this expression
	// carries a !dbg DILocation (per-line stepping). Save/restore so the
	// caller's position is unaffected when this returns — a sub-expression's
	// position only applies to its own instructions, not subsequent ones in
	// the caller's node. Statements set their own position in emitStatement.
	if g.debugInfo {
		savedLine, savedCol := g.dbg.curLine, g.dbg.curCol
		g.setDbgNode(node)
		defer func() {
			g.dbg.curLine, g.dbg.curCol = savedLine, savedCol
		}()
	}
	switch e := node.(type) {
	case *ast.IntegerLiteral:
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 0, %d", r, e.Value))
		return r, "i64", nil

	case *ast.FloatLiteral:
		r := g.tmp()
		// v0.5.9: %f fixed 6 decimals truncated 0.0000005 → 0.000000; emit the
		// shortest round-trip literal so small floats survive into IR. LLVM
		// requires a decimal point in float constants, so normalize "1e+20" →
		// "1.0e+20", "3" → "3.0".
		g.line(fmt.Sprintf("  %s = fadd double 0.0, %s", r, llvmFloatLit(e.Value)))
		return r, "double", nil

	case *ast.BooleanLiteral:
		r := g.tmp()
		val := 0
		if e.Value {
			val = 1
		}
		g.line(fmt.Sprintf("  %s = add i1 0, %d", r, val))
		return r, "i1", nil

	case *ast.StringLiteral:
		strReg := g.addString(e.Value)
		size := len(e.Value) + 1
		ptr := g.ptrTo(strReg, size)
		return ptr, "ptr", nil

	case *ast.NilLiteral:
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = inttoptr i64 0 to ptr", r))
		return r, "ptr", nil

	case *ast.Identifier:
		return g.emitIdentLoad(e.Value)

	case *ast.InfixExpression:
		return g.emitInfix(e)

	case *ast.PrefixExpression:
		return g.emitPrefix(e)

	case *ast.CallExpression:
		return g.emitCall(e)

	case *ast.IndexExpression:
		return g.emitArrayIndex(e, false)

	case *ast.MemberExpression:
		return g.emitMember(e)

	case *ast.IsExpression:
		return g.emitIsExpr(e)

	case *ast.TypeCastExpression:
		return g.emitAsExpr(e)

	case *ast.StringInterpolation:
		return g.emitStringInterpolation(e)

	case *ast.LambdaExpression:
		// Lambdas lower to a named function + env struct + closure pair.
		// See lambda.go for the full lowering.
		return g.emitLambda(e)

	case *ast.ArrayLiteral:
		// v0.5.4: array literal → {ptr,len,cap} slice struct value (SSA, via
		// insertvalue — not an alloca ptr, so downstream `store {ptr,i64,i64} %v`
		// works directly for both call-returned slices and literals).
		n := int64(len(e.Elements))
		bufSize := int64(8 * (n + 1))
		buf := g.tmp()
		g.line(fmt.Sprintf("  %s = %s", buf, g.mallocCall(fmt.Sprintf("%d", bufSize))))
		lenPtr := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i64, ptr %s, i64 0", lenPtr, buf))
		g.line(fmt.Sprintf("  store i64 %d, ptr %s", n, lenPtr))
		for i, elem := range e.Elements {
			v, _, err := g.emitExpr(elem)
			if err != nil {
				return "", "", err
			}
			ep := g.tmp()
			g.line(fmt.Sprintf("  %s = getelementptr inbounds i64, ptr %s, i64 %d", ep, buf, int64(i+1)))
			g.line(fmt.Sprintf("  store i64 %s, ptr %s", v, ep))
		}
		// Build slice struct via insertvalue (SSA value, not alloca).
		sliceVal := g.tmp()
		g.line(fmt.Sprintf("  %s = insertvalue { ptr, i64, i64 } undef, ptr %s, 0", sliceVal, buf))
		sliceVal2 := g.tmp()
		g.line(fmt.Sprintf("  %s = insertvalue { ptr, i64, i64 } %s, i64 %d, 1", sliceVal2, sliceVal, n))
		sliceVal3 := g.tmp()
		g.line(fmt.Sprintf("  %s = insertvalue { ptr, i64, i64 } %s, i64 %d, 2", sliceVal3, sliceVal2, n))
		return sliceVal3, "{ ptr, i64, i64 }", nil

	case *ast.SliceExpression:
		// String slice s[start:end] — allocate a new buffer, memcpy the
		// substring [start, end) from the base pointer, null-terminate, and
		// return the new ptr. For now only string slicing is supported (array
		// slicing would need to track element size and return a slice struct).
		base, baseType, err := g.emitExpr(e.Left)
		if err != nil {
			return "", "", err
		}
		if baseType != "ptr" {
			// Non-string slice (e.g. array[lo:hi]) not yet implemented.
			return base, baseType, nil
		}

		low, _, err := g.emitExpr(e.Low)
		if err != nil {
			return "", "", err
		}
		high, _, err := g.emitExpr(e.High)
		if err != nil {
			return "", "", err
		}

		// length = high - low
		length := g.tmp()
		g.line(fmt.Sprintf("  %s = sub i64 %s, %s", length, high, low))

		// Allocate length + 1 (for null terminator)
		allocSize := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 %s, 1", allocSize, length))
		buf := g.tmp()
		g.line(fmt.Sprintf("  %s = %s", buf, g.mallocCall(allocSize)))

		// src = base + low
		src := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", src, base, low))

		// memcpy(buf, src, length)
		g.line(fmt.Sprintf("  call ptr @memcpy(ptr %s, ptr %s, i64 %s)", buf, src, length))

		// Write null terminator: buf[length] = '\0'
		termPtr := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", termPtr, buf, length))
		g.line(fmt.Sprintf("  store i8 0, ptr %s", termPtr))

		return buf, "ptr", nil

	case *ast.TupleLiteral:
		// Tuple literals for multi-return — return the first element as a
		// conservative fallback (multi-return lowering is complex in LLVM SSA).
		if len(e.Elements) == 0 {
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = add i64 0, 0 ; empty tuple", r))
			return r, "i64", nil
		}
		return g.emitExpr(e.Elements[0])

	case *ast.AwaitExpression:
		// Async/await is not supported in the LLVM backend. Emit the inner
		// expression synchronously so surrounding code still type-checks.
		return g.emitExpr(e.Expression)

	default:
		// Unknown expression — emit zero
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 0, 0 ; unhandled expr %T", r, node))
		return r, "i64", nil
	}
}

func (g *Generator) emitIdentLoad(name string) (string, string, error) {
	// Check if it's a constant first — constants are resolved by re-evaluating
	// their literal value expression inline (no storage allocated).
	if constExpr, ok := g.constants[name]; ok {
		return g.emitExpr(constExpr)
	}

	// v0.7.0 P1: `self` is the receiver *parameter* (ptr %self), not an
	// alloca holding a value — loading it would dereference the object
	// header (vtable ptr). Pass the pointer itself (e.g. `Foo(self)`).
	if name == "self" {
		if reg, ok := g.locals["self"]; ok && reg == "%self" {
			return "%self", "ptr", nil
		}
	}

	// v0.5.4: check LOCALS before globals — a local variable (e.g. the loop
	// counter `i` in `for i := 0 to N do stmts[i]`) must shadow a same-named
	// global (e.g. main's global `i`). Without this, `stmts[i]` loads the
	// global i (stale value from an outer scope) instead of the local loop
	// counter → wrong index → null element → all `is` checks fail → empty output.
	if allocaReg, ok := g.locals[name]; ok {
		// v0.6.10: var output param — the alloca holds a POINTER to the
		// caller's slot; a read loads the pointer then dereferences it.
		if g.varParams[name] {
			ptr := g.tmp()
			g.line(fmt.Sprintf("  %s = load ptr, ptr %s", ptr, allocaReg))
			vt := "i64"
			if t, ok := g.varParamTypes[name]; ok {
				vt = t
			}
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = load %s, ptr %s", r, llvmLoadType(vt), ptr))
			return r, vt, nil
		}
		// v0.5.4: the `result` variable is the function's return slot.
		if name == "result" && g.resultLLVMType != "" {
			llvmT := g.resultLLVMType
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = load %s, ptr %%result", r, llvmLoadType(llvmT)))
			return r, llvmT, nil
		}
		// v0.5.4: Args builtin — registered in arrayInfo so Length/Args[i] work.
		if name == "Args" {
			g.needArgs = true
			g.arrayInfo["Args"] = &arrayInfo{IsDynamic: true, ElementType: "ptr", ElementKylixType: "String"}
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = load { ptr, i64, i64 }, ptr @__kylix_args", r))
			return r, "{ ptr, i64, i64 }", nil
		}
		// v0.5.4: global variable registered in locals by registerGlobalsInScope.
		// But a REAL local (alloca %v_*) takes precedence — if the alloca starts
		// with %v_ or is %self, it's a local. If it's @__kylix_g_*, it's a global.
		if strings.HasPrefix(allocaReg, "@__kylix_g_") {
			llvmT := g.globalTypes[name]
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = load %s, ptr %s", r, llvmLoadType(llvmT), allocaReg))
			return r, llvmT, nil
		}
		// Determine type from alloca name convention: %v_name_TYPE
		llvmT := "i64" // default
		// v0.7.0 P3: a Variant param (or local whose alloca name lost the _var
		// suffix — method params suffix by LLVM type, and Variant lowers to
		// ptr → _str) carries a box pointer. localTypes holds the Kylix type
		// name, which is authoritative here: return the "variant" pseudo-type
		// so downstream dispatch (compare/arith/VariantToStr/WriteLn) boxes and
		// unboxes correctly instead of treating the box as a plain string. IR
		// shape is unchanged (llvmLoadType(variantT) == ptr).
		if kylixT, ok := g.localTypes[name]; ok && isVariantTypeName(kylixT) {
			llvmT = variantT
		} else if strings.HasSuffix(allocaReg, "_bool") {
			llvmT = "i1"
		} else if strings.HasSuffix(allocaReg, "_real") {
			llvmT = "double"
		} else if strings.HasSuffix(allocaReg, "_str") {
			llvmT = "ptr"
		} else if strings.HasSuffix(allocaReg, "_dyn") {
			llvmT = "{ ptr, i64, i64 }"
		} else if strings.HasSuffix(allocaReg, "_map") {
			llvmT = "ptr"
		} else if strings.HasSuffix(allocaReg, "_var") {
			llvmT = variantT
		} else if kylixT, ok := g.localTypes[name]; ok {
			if _, isClass := g.classes[kylixT]; isClass {
				llvmT = "ptr"
			}
		}
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = load %s, ptr %s", r, llvmLoadType(llvmT), allocaReg))
		return r, llvmT, nil
	}

	// v0.5.4: global variable not shadowed by a local.
	if sym, ok := g.globals[name]; ok {
		llvmT := g.globalTypes[name]
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = load %s, ptr %s", r, llvmLoadType(llvmT), sym))
		return r, llvmT, nil
	}

	// v0.5.4: Args builtin when not in locals (shouldn't happen with
	// registerGlobalsInScope, but as a fallback).
	if name == "Args" {
		g.needArgs = true
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = load { ptr, i64, i64 }, ptr @__kylix_args", r))
		return r, "{ ptr, i64, i64 }", nil
	}

	r := g.tmp()
	g.line(fmt.Sprintf("  %s = add i64 0, 0 ; undefined var %s", r, name))
	return r, "i64", nil
}

// llvmLoadType returns the real LLVM IR type to use in a load instruction for
// the given (possibly pseudo) codegen type. The "variant" pseudo-type maps to
// ptr (a box pointer is what's actually stored in the slot).
func llvmLoadType(t string) string {
	if t == variantT {
		return "ptr"
	}
	return t
}

func (g *Generator) emitInfix(e *ast.InfixExpression) (string, string, error) {
	lv, lt, err := g.emitExpr(e.Left)
	if err != nil {
		return "", "", err
	}
	rv, rt, err := g.emitExpr(e.Right)
	if err != nil {
		return "", "", err
	}

	// v0.5.0: Variant-aware comparison. If either operand is a Variant box
	// (pseudo-type "variant") and the operator is relational, box the other
	// operand and dispatch to the runtime comparator (numeric coercion + tag
	// dispatch). Placed BEFORE the string-concat/coerce/numeric paths so a
	// Variant never reaches the ptr/i64 strcmp/icmp paths (which would
	// miscompare the box pointer or type-mismatch).
	if isVariantOperand(lt) || isVariantOperand(rt) {
		if isComparisonOp(e.Operator) {
			return g.emitVariantCompare(e.Operator, lv, lt, rv, rt)
		}
		// v0.5.1: Variant arithmetic (+,-,*,/) dispatches to the runtime
		// (str concat for +, int/double per tag). Returns a Variant box.
		if isArithOp(e.Operator) {
			return g.emitVariantArith(e.Operator, lv, lt, rv, rt)
		}
		// Unrecognized operator on a Variant operand — safe zero stub
		// (defensive; comparison and all arithmetic ops dispatch above).
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 0, 0 ; variant op %q unsupported", r, e.Operator))
		return r, "i64", nil
	}

	// String concatenation: `+` on two ptr (string) operands → malloc + strcat.
	// (Pascal `+` on strings concatenates; numeric `+` adds.)
	if e.Operator == "+" && (lt == "ptr" || rt == "ptr") {
		return g.emitStringConcat(lv, rv), "ptr", nil
	}

	// v0.5.4: emitMember returns a Kylix class name (e.g. "TExpression") as the
	// llvmType for class-typed fields so downstream method dispatch resolves the
	// receiver. For arithmetic/comparison ops, normalize it to "ptr" (the actual
	// LLVM type) so type-based dispatch (isFloat, icmp, ptr-compare) works.
	if _, isClass := g.classes[lt]; isClass {
		lt = "ptr"
	}
	if _, isClass := g.classes[rt]; isClass {
		rt = "ptr"
	}

	// Coerce mixed int/double operands to a common type (double wins) so
	// arithmetic/comparison ops never mix i64 and double operands.
	if lt != rt {
		if lt == "double" && rt == "i64" {
			rv, rt = g.coerceValue(rv, rt, "double")
		} else if lt == "i64" && rt == "double" {
			lv, lt = g.coerceValue(lv, lt, "double")
		}
	}

	// String comparison: `=`/`<>`/`<`/`<=`/`>`/`>=` on ptr (string) operands
	// use strcmp (lexicographic), not icmp (which would compare the pointer
	// addresses, not the string contents).
	//
	// Exception: pointer-vs-nil comparisons (e.g. `if c <> nil`) must use icmp
	// on the raw pointer value, NOT strcmp — calling strcmp against a null
	// pointer would dereference it and segfault. Detect nil by AST node type
	// since by this point the nil literal has already been lowered to a plain
	// ptr register indistinguishable from a string ptr.
	isStringCmp := lt == "ptr" && rt == "ptr" && !isNilNode(e.Left) && !isNilNode(e.Right)
	switch e.Operator {
	case "=", "<>", "<", "<=", ">", ">=":
		if isStringCmp {
			return g.emitStringCompare(e.Operator, lv, rv)
		}
		// Pointer-vs-nil (or any ptr-ptr that isn't a string cmp): use icmp
		// on the raw pointers.
		if lt == "ptr" && rt == "ptr" {
			return g.emitPtrCompare(e.Operator, lv, rv)
		}
	}

	r := g.tmp()

	isFloat := lt == "double"
	switch e.Operator {
	case "+":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fadd double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = add i64 %s, %s", r, lv, rv))
		}
		return r, lt, nil
	case "-":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fsub double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = sub i64 %s, %s", r, lv, rv))
		}
		return r, lt, nil
	case "*":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fmul double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = mul i64 %s, %s", r, lv, rv))
		}
		return r, lt, nil
	case "/", "div":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fdiv double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = sdiv i64 %s, %s", r, lv, rv))
		}
		return r, lt, nil
	case "mod":
		g.line(fmt.Sprintf("  %s = srem i64 %s, %s", r, lv, rv))
		return r, "i64", nil
	case "=":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fcmp oeq double %s, %s", r, lv, rv))
		} else if lt == "i1" || rt == "i1" {
			// v0.5.4: Boolean comparison — operands are i1, not i64.
			g.line(fmt.Sprintf("  %s = icmp eq i1 %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = icmp eq i64 %s, %s", r, lv, rv))
		}
		return r, "i1", nil
	case "<>":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fcmp one double %s, %s", r, lv, rv))
		} else if lt == "i1" || rt == "i1" {
			// v0.5.4: Boolean comparison — operands are i1, not i64.
			g.line(fmt.Sprintf("  %s = icmp ne i1 %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = icmp ne i64 %s, %s", r, lv, rv))
		}
		return r, "i1", nil
	case "<":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fcmp olt double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = icmp slt i64 %s, %s", r, lv, rv))
		}
		return r, "i1", nil
	case "<=":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fcmp ole double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = icmp sle i64 %s, %s", r, lv, rv))
		}
		return r, "i1", nil
	case ">":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fcmp ogt double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = icmp sgt i64 %s, %s", r, lv, rv))
		}
		return r, "i1", nil
	case ">=":
		if isFloat {
			g.line(fmt.Sprintf("  %s = fcmp oge double %s, %s", r, lv, rv))
		} else {
			g.line(fmt.Sprintf("  %s = icmp sge i64 %s, %s", r, lv, rv))
		}
		return r, "i1", nil
	case "and":
		g.line(fmt.Sprintf("  %s = and i1 %s, %s", r, lv, rv))
		return r, "i1", nil
	case "or":
		g.line(fmt.Sprintf("  %s = or i1 %s, %s", r, lv, rv))
		return r, "i1", nil
	default:
		g.line(fmt.Sprintf("  %s = add i64 %s, 0 ; unhandled op %s", r, lv, e.Operator))
		return r, lt, nil
	}
}

// isNilNode reports whether e is a `nil` literal AST node. Used to steer
// ptr-ptr comparisons away from strcmp (which would dereference null) toward
// raw pointer icmp.
func isNilNode(e ast.Expression) bool {
	_, ok := e.(*ast.NilLiteral)
	return ok
}

// emitPtrCompare lowers =/<> on two ptr operands as a raw pointer equality
// test (icmp eq/ne ptr). Ordering comparisons (<, <=, >, >=) on pointers are
// also lowered with icmp slt/sle/sgt/sge — well-defined for pointers in LLVM.
func (g *Generator) emitPtrCompare(op, lv, rv string) (string, string, error) {
	r := g.tmp()
	switch op {
	case "=":
		g.line(fmt.Sprintf("  %s = icmp eq ptr %s, %s", r, lv, rv))
	case "<>":
		g.line(fmt.Sprintf("  %s = icmp ne ptr %s, %s", r, lv, rv))
	case "<":
		g.line(fmt.Sprintf("  %s = icmp slt ptr %s, %s", r, lv, rv))
	case "<=":
		g.line(fmt.Sprintf("  %s = icmp sle ptr %s, %s", r, lv, rv))
	case ">":
		g.line(fmt.Sprintf("  %s = icmp sgt ptr %s, %s", r, lv, rv))
	case ">=":
		g.line(fmt.Sprintf("  %s = icmp sge ptr %s, %s", r, lv, rv))
	}
	return r, "i1", nil
}

// emitStringCompare lowers a Pascal comparison operator applied to two String
// (ptr) operands via libc strcmp, which returns <0/0/>0 for lexicographic
// less-than/equal/greater-than. icmp on the raw pointers would compare
// addresses, not string contents, so this must not go through emitInfix's
// normal numeric-comparison path.
func (g *Generator) emitStringCompare(op, lv, rv string) (string, string, error) {
	// v0.5.6: null-guard operands. Unset String fields (e.g. a class with no
	// parent → cd.Parent) are null ptrs in the LLVM backend (Go backend uses
	// "" by default). strcmp(null, ...) segfaults, so normalize null → the
	// empty-string global before comparing.
	lv = g.nullGuardString(lv)
	rv = g.nullGuardString(rv)
	cmp := g.tmp()
	g.line(fmt.Sprintf("  %s = call i32 @strcmp(ptr %s, ptr %s)", cmp, lv, rv))
	r := g.tmp()
	switch op {
	case "=":
		g.line(fmt.Sprintf("  %s = icmp eq i32 %s, 0", r, cmp))
	case "<>":
		g.line(fmt.Sprintf("  %s = icmp ne i32 %s, 0", r, cmp))
	case "<":
		g.line(fmt.Sprintf("  %s = icmp slt i32 %s, 0", r, cmp))
	case "<=":
		g.line(fmt.Sprintf("  %s = icmp sle i32 %s, 0", r, cmp))
	case ">":
		g.line(fmt.Sprintf("  %s = icmp sgt i32 %s, 0", r, cmp))
	case ">=":
		g.line(fmt.Sprintf("  %s = icmp sge i32 %s, 0", r, cmp))
	}
	return r, "i1", nil
}

func (g *Generator) emitPrefix(e *ast.PrefixExpression) (string, string, error) {
	v, t, err := g.emitExpr(e.Right)
	if err != nil {
		return "", "", err
	}
	r := g.tmp()
	switch e.Operator {
	case "not":
		g.line(fmt.Sprintf("  %s = xor i1 %s, 1", r, v))
		return r, "i1", nil
	case "-":
		if t == "double" {
			g.line(fmt.Sprintf("  %s = fneg double %s", r, v))
		} else {
			g.line(fmt.Sprintf("  %s = sub i64 0, %s", r, v))
		}
		return r, t, nil
	default:
		return v, t, nil
	}
}

// emitStringConcat concatenates two string pointers (ptr operands) into a
// freshly malloc'd buffer via strcpy + strcat, returning the result ptr.
// v0.5.6: the buffer is sized to strlen(lv)+strlen(rv)+1. Previously every
// concat did `malloc(512)` — a fixed 512-byte buffer that overflowed as soon
// as the accumulated result exceeded 512 bytes (strcpy/strcat wrote past the
// end → heap corruption → garbage leaked into the output). This bit the
// bootstrap hard: generator.klx builds the entire Go output by repeatedly
// doing `self.Output := self.Output + s`, so once Output crossed 512 bytes the
// buffer overflowed and the generated Go got corrupted (stray "strings.",
// unescaped newlines inside string literals → "newline in string" errors,
// making the bootstrap's output non-compilable for any non-trivial program).
func (g *Generator) emitStringConcat(lv, rv string) string {
	// v0.5.6: null-guard operands (unset String fields are null ptrs;
	// strcpy/strcat/strlen on null segfaults). See emitStringCompare.
	lv = g.nullGuardString(lv)
	rv = g.nullGuardString(rv)
	lenL := g.tmp()
	g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr noundef %s)", lenL, lv))
	lenR := g.tmp()
	g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr noundef %s)", lenR, rv))
	size := g.tmp()
	g.line(fmt.Sprintf("  %s = add i64 %s, %s", size, lenL, lenR))
	size1 := g.tmp()
	g.line(fmt.Sprintf("  %s = add i64 %s, 1", size1, size))
	buf := g.tmp()
	g.line(fmt.Sprintf("  %s = %s", buf, g.mallocCall(size1)))
	g.line(fmt.Sprintf("  call ptr @strcpy(ptr %s, ptr %s)", buf, lv))
	g.line(fmt.Sprintf("  call ptr @strcat(ptr %s, ptr %s)", buf, rv))
	return buf
}

// nullGuardString returns a register equal to v, except null is replaced with
// the empty-string global. The LLVM backend represents unset String fields as
// null ptrs (Go backend uses ""), and libc string routines (strcmp/strlen/
// strcpy/strcat) segfault on null. Routing every string operand through this
// normalizes null → "" so the two backends agree. v0.5.6.
func (g *Generator) nullGuardString(v string) string {
	isNull := g.tmp()
	g.line(fmt.Sprintf("  %s = icmp eq ptr %s, null", isNull, v))
	r := g.tmp()
	g.line(fmt.Sprintf("  %s = select i1 %s, ptr @__kylix_emptystr, ptr %s", r, isNull, v))
	return r
}

// emitCall generates a function call expression.
func (g *Generator) emitCall(e *ast.CallExpression) (string, string, error) {
	// stdlib module function call: `sysutil.ReadFile(path)` — MemberExpression
	// whose Object is an imported stdlib module name. Dispatch to libc-backed
	// IR before the generic method-call path treats `sysutil` as a receiver.
	if member, ok := e.Function.(*ast.MemberExpression); ok {
		if ident, ok := member.Object.(*ast.Identifier); ok && g.isStdlibModule(ident.Value) {
			return g.emitStdlibCall(ident.Value, member.Member, e.Arguments)
		}
		return g.emitMethodCall(member, e.Arguments)
	}

	funcName := ""
	if ident, ok := e.Function.(*ast.Identifier); ok {
		funcName = ident.Value
	}

	// Halt terminates the process, unlike Pascal Exit (return).
	if funcName == "Halt" {
		if len(e.Arguments) != 1 {
			return "", "", fmt.Errorf("Halt expects one integer exit code")
		}
		v, typ, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		if typ != "i64" {
			return "", "", fmt.Errorf("Halt expects an integer exit code")
		}
		code := g.tmp()
		g.line(fmt.Sprintf("  %s = trunc i64 %s to i32", code, v))
		g.line(fmt.Sprintf("  call void @exit(i32 %s)", code))
		return "0", "void", nil
	}

	// v0.5.4: Ord(s) builtin — return the ASCII code of the first char (0 if empty).
	if funcName == "Ord" && len(e.Arguments) == 1 {
		s, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		ch := g.tmp()
		g.line(fmt.Sprintf("  %s = load i8, ptr %s", ch, s))
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = zext i8 %s to i64", r, ch))
		return r, "i64", nil
	}

	// v0.5.4: StrToInt64(s) → atoll(s) (i64); StrToFloat(s) → strtod(s, nil) (double).
	// v0.10.0 P2: StrToInt is a host-side alias for StrToInt64 (v0.7.0 P1);
	// map it to the same atoll path instead of an undefined @StrToInt call.
	if (funcName == "StrToInt64" || funcName == "StrToInt" || funcName == "StrToFloat") && len(e.Arguments) == 1 {
		s, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		if funcName == "StrToInt64" || funcName == "StrToInt" {
			g.needAtoll = true
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = call i64 @atoll(ptr %s)", r, s))
			return r, "i64", nil
		}
		g.needStrtod = true
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call double @strtod(ptr %s, ptr null)", r, s))
		return r, "double", nil
	}

	// v0.5.4: ReadFile(path) builtin — read a file into a heap-allocated,
	// null-terminated string. The bootstrap reads .klx sources with this.
	// Implemented with libc fopen/fseek/ftell/malloc/fread so it works without
	// a Go stdlib. Returns "" (empty ptr to a NUL) on failure.
	//
	// v0.12.0: when the program bakes files in with [Embed], the embedded table
	// is consulted first — a hit skips the filesystem entirely, so a built
	// binary needs no views/ or static/ directory beside it.
	if funcName == "ReadFile" && len(e.Arguments) == 1 {
		path, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		g.needReadFile = true
		mode := g.addString("r")
		modePtr := g.ptrTo(mode, 2)
		// Use an alloca for the return value (can't store to a string constant).
		retSlot := g.tmp()
		g.line(fmt.Sprintf("  %s = alloca ptr, align 8", retSlot))
		emptyStr := g.addString("")
		emptyPtr := g.ptrTo(emptyStr, 1)
		g.line(fmt.Sprintf("  store ptr %s, ptr %s", emptyPtr, retSlot))
		exitLbl := g.label()
		if g.hasEmbedded {
			emb := g.tmp()
			g.line(fmt.Sprintf("  %s = call ptr @__kylix_embed_get(ptr %s)", emb, path))
			embNull := g.tmp()
			g.line(fmt.Sprintf("  %s = icmp eq ptr %s, null", embNull, emb))
			fsLbl := g.label()
			embLbl := g.label()
			g.line(fmt.Sprintf("  br i1 %s, label %%%s, label %%%s", embNull, fsLbl, embLbl))
			g.line(fmt.Sprintf("%s:", embLbl))
			g.line(fmt.Sprintf("  store ptr %s, ptr %s", emb, retSlot))
			g.line(fmt.Sprintf("  br label %%%s", exitLbl))
			g.line(fmt.Sprintf("%s:", fsLbl))
		}
		fp := g.tmp()
		g.line(fmt.Sprintf("  %s = call ptr @fopen(ptr %s, ptr %s)", fp, path, modePtr))
		nullCk := g.tmp()
		g.line(fmt.Sprintf("  %s = icmp eq ptr %s, null", nullCk, fp))
		okLbl := g.label()
		g.line(fmt.Sprintf("  br i1 %s, label %%%s, label %%%s", nullCk, exitLbl, okLbl))
		g.line(fmt.Sprintf("%s:", okLbl))
		g.line(fmt.Sprintf("  call i32 @fseek(ptr %s, i64 0, i32 2)", fp)) // SEEK_END=2
		sizeReg := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @ftell(ptr %s)", sizeReg, fp))
		g.line(fmt.Sprintf("  call i32 @fseek(ptr %s, i64 0, i32 0)", fp)) // SEEK_SET=0
		allocSize := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 %s, 1", allocSize, sizeReg))
		buf := g.tmp()
		g.line(fmt.Sprintf("  %s = %s", buf, g.mallocCall(allocSize)))
		readN := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @fread(ptr %s, i64 1, i64 %s, ptr %s)", readN, buf, sizeReg, fp))
		_ = readN
		term := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", term, buf, sizeReg))
		g.line(fmt.Sprintf("  store i8 0, ptr %s", term))
		g.line(fmt.Sprintf("  call i32 @fclose(ptr %s)", fp))
		g.line(fmt.Sprintf("  store ptr %s, ptr %s", buf, retSlot))
		g.line(fmt.Sprintf("  br label %%%s", exitLbl))
		g.line(fmt.Sprintf("%s:", exitLbl))
		res := g.tmp()
		g.line(fmt.Sprintf("  %s = load ptr, ptr %s", res, retSlot))
		return res, "ptr", nil
	}

	// Bare-name stdlib call: `ReadFile(...)` (no `sysutil.` qualifier) resolved
	// to an imported module. User-defined functions (in funcSigs) take
	// precedence, matching the Go backend's resolveStdlibFunc behavior.
	if funcName != "" && g.funcSigs[funcName] == nil {
		if mod, ok := g.resolveStdlibBareCall(funcName); ok {
			return g.emitStdlibCall(mod, funcName, e.Arguments)
		}
	}

	// Closure call: callee is a local variable holding a closure value.
	// Indirect-call through {func_ptr, env_ptr} (see lambda.go).
	if funcName != "" && g.closureLocals[funcName] {
		return g.emitClosureCall(funcName, e.Arguments)
	}

	// Built-in: WriteLn — 0, 1, or multiple arguments.
	if funcName == "WriteLn" {
		if len(e.Arguments) == 0 {
			// Empty WriteLn → puts("") → newline.
			emptyReg := g.addString("")
			emptyPtr := g.ptrTo(emptyReg, 1)
			r := g.tmp()
			g.line(fmt.Sprintf("  %s = call i32 @puts(ptr noundef %s)", r, emptyPtr))
			return "0", "void", nil
		}
		if len(e.Arguments) == 1 {
			return g.emitWriteLn(e.Arguments[0])
		}
		// Multiple args: build interpolation buffer and puts it.
		return g.emitWriteLnMulti(e.Arguments)
	}

	// Built-in: Write — 1 or multiple arguments (no newline).
	if funcName == "Write" {
		if len(e.Arguments) == 1 {
			return g.emitWrite(e.Arguments[0])
		}
		if len(e.Arguments) > 1 {
			for _, arg := range e.Arguments {
				if _, _, err := g.emitWrite(arg); err != nil {
					return "", "", err
				}
			}
			return "0", "void", nil
		}
	}

	// Built-in: IntToStr(n)
	if funcName == "IntToStr" && len(e.Arguments) == 1 {
		return g.emitIntToStr(e.Arguments[0])
	}

	// v0.6.9 P4: WriteOut(s) — unbounded stdout write (write(1, s, strlen)).
	// The WriteLn path uses a fixed 512-byte buffer; the bootstrap's whole
	// emitted IR (megabytes) needs a real write.
	if funcName == "WriteOut" && len(e.Arguments) == 1 {
		v, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		n := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr %s)", n, v))
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @write(i32 1, ptr %s, i64 %s)", r, v, n))
		return r, "i64", nil
	}

	// v0.6.9 P4: EProg(s) — stderr progress probe (fprintf(stderr, "%s\n", s)).
	// A bootstrap self-emit run leaves a live trail on stderr even if the
	// process is OOM-killed mid-emit. bootstrap emitter has the matching
	// EProg dispatch in EmitPlainCall.
	if funcName == "EProg" && len(e.Arguments) == 1 {
		v, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		n := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr %s)", n, v))
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @write(i32 2, ptr %s, i64 %s)", r, v, n))
		return r, "i64", nil
	}

	// v0.6.1: FloatToStr(x) → snprintf("%.17g"). Without this the bootstrap
	// (src/generator.klx calls FloatToStr for float literal emission) lowered it
	// to a call on an unknown function returning i64, so the String result was
	// truncated to i64 and interface-method arg types mismatched.
	if funcName == "FloatToStr" && len(e.Arguments) == 1 {
		return g.emitFloatToStr(e.Arguments[0])
	}

	// v0.7.0 P3: VariantToStr(v) — string form of a Variant (plain scalars
	// are boxed first; the helper dispatches on the box tag: int→%lld,
	// float→%.15g, bool→true/false, str→raw, nil→""). Go side emits
	// fmt.Sprintf("%v", ...) — same output for the int/str/bool cases.
	if funcName == "VariantToStr" && len(e.Arguments) == 1 {
		v, vt, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		box := g.emitVariantBox(v, vt)
		return g.emitVariantAsStr(box), "ptr", nil
	}

	// v0.7.0 P0b: error('msg') → the message string ptr itself. LLVM error
	// values are nullable message strings (nil lowers to a null ptr).
	if funcName == "error" && len(e.Arguments) == 1 {
		return g.emitExpr(e.Arguments[0])
	}

	// v0.7.0 P0b: ErrorStr(err) → null-guarded message ("" for nil).
	if funcName == "ErrorStr" && len(e.Arguments) == 1 {
		v, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		isNull := g.tmp()
		g.line(fmt.Sprintf("  %s = icmp eq ptr %s, null", isNull, v))
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = select i1 %s, ptr @__kylix_emptystr, ptr %s", r, isNull, v))
		return r, "ptr", nil
	}

	// Built-in: Length(s)
	if funcName == "Length" && len(e.Arguments) == 1 {
		// v0.5.0: Length(arr) for a dynamic/static array must read the array's
		// length (slice len word / static count), not strlen the data pointer.
		// emitArrayLength already exists but was never wired up (dead code).
		if ident, ok := e.Arguments[0].(*ast.Identifier); ok {
			if _, hasInfo := g.arrayInfo[ident.Value]; hasInfo {
				return g.emitArrayLength(e.Arguments[0])
			}
		}
		return g.emitLength(e.Arguments[0])
	}

	// v0.5.4: append(slice, elem) → new {ptr,len,cap} slice with elem appended.
	// Grows capacity (doubling) via realloc when len==cap. Returns an SSA slice
	// struct value. The bootstrap appends to dynamic arrays pervasively
	// (Errors, Declarations, Statements, ...).
	if funcName == "append" && len(e.Arguments) == 2 {
		return g.emitAppend(e.Arguments[0], e.Arguments[1])
	}

	// v0.5.4: LowerCase(s)/UpperCase(s) → ptr to a heap-allocated lower/upper
	// copy (via libc tolower/toupper per char). The bootstrap uses these for
	// keyword matching (LookupIdent).
	if (funcName == "LowerCase" || funcName == "UpperCase") && len(e.Arguments) == 1 {
		src, _, err := g.emitExpr(e.Arguments[0])
		if err != nil {
			return "", "", err
		}
		g.needToLower = true
		// strlen(src) + 1 for the new buffer.
		n := g.tmp()
		g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr noundef %s)", n, src))
		sizeReg := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 %s, 1", sizeReg, n))
		buf := g.tmp()
		g.line(fmt.Sprintf("  %s = %s", buf, g.mallocCall(sizeReg)))
		fn := "tolower"
		if funcName == "UpperCase" {
			fn = "toupper"
		}
		// Loop i from 0 to n, copying each char lower/upper-cased.
		i := g.tmp()
		g.line(fmt.Sprintf("  %s = alloca i64, align 8", i))
		g.line(fmt.Sprintf("  store i64 0, ptr %s", i))
		header := g.label()
		body := g.label()
		exit := g.label()
		g.line(fmt.Sprintf("  br label %%%s", header))
		g.line(fmt.Sprintf("%s:", header))
		icur := g.tmp()
		g.line(fmt.Sprintf("  %s = load i64, ptr %s", icur, i))
		cond := g.tmp()
		g.line(fmt.Sprintf("  %s = icmp slt i64 %s, %s", cond, icur, n))
		g.line(fmt.Sprintf("  br i1 %s, label %%%s, label %%%s", cond, body, exit))
		g.line(fmt.Sprintf("%s:", body))
		srcp := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", srcp, src, icur))
		ch := g.tmp()
		g.line(fmt.Sprintf("  %s = load i8, ptr %s", ch, srcp))
		chext := g.tmp()
		g.line(fmt.Sprintf("  %s = zext i8 %s to i32", chext, ch))
		res := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 @%s(i32 %s)", res, fn, chext))
		resc := g.tmp()
		g.line(fmt.Sprintf("  %s = trunc i32 %s to i8", resc, res))
		dstp := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", dstp, buf, icur))
		g.line(fmt.Sprintf("  store i8 %s, ptr %s", resc, dstp))
		inext := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 %s, 1", inext, icur))
		g.line(fmt.Sprintf("  store i64 %s, ptr %s", inext, i))
		g.line(fmt.Sprintf("  br label %%%s", header))
		g.line(fmt.Sprintf("%s:", exit))
		// Null-terminate.
		term := g.tmp()
		g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", term, buf, n))
		g.line(fmt.Sprintf("  store i8 0, ptr %s", term))
		return buf, "ptr", nil
	}

	// Generic function call
	sig := g.funcSigs[funcName]
	// v0.6.10: for `var` output params, the argument must be passed by address.
	// If the arg is a plain local (alloca), use its alloca directly; otherwise
	// allocate a temp slot and store the value so we can pass &temp.
	var argAllocas = map[int]string{}
	for i, a := range e.Arguments {
		if sig != nil && i < len(sig.Parameters) && sig.Parameters[i].IsVar {
			if id, ok := a.(*ast.Identifier); ok {
				if reg, ok := g.locals[id.Value]; ok && !g.varParams[id.Value] {
					argAllocas[i] = reg
				}
			}
		}
	}

	var argRegs []string
	var argTypes []string
	for i, arg := range e.Arguments {
		r, t, err := g.emitExpr(arg)
		if err != nil {
			return "", "", err
		}
		// Coerce the argument to match the declared parameter type (e.g. an
		// Integer literal passed to a Real parameter needs sitofp).
		if sig != nil && i < len(sig.Parameters) && sig.Parameters[i].Type != nil {
			// v0.6.3: a Variant parameter receives the boxed value as-is —
			// coercing variant→ptr here would as_str it and pass a plain string
			// to a Variant param (crashing the callee's `<> nil`). GetVar() and
			// stdlib calls (e.g. JwtVerify) return "variant"; both must stay boxed.
			// v0.7.0 P3: a plain scalar passed to a Variant param is boxed here.
			if isVariantType(sig.Parameters[i].Type) {
				// The box's real IR type is ptr; the "variant" pseudo-type is
				// codegen-only and would emit an invalid `call f(variant %x)`.
				if t == variantT {
					t = "ptr"
				} else {
					r = g.emitVariantBox(r, t)
					t = "ptr"
				}
			} else {
				wantT := g.llvmTypeOfExpr(sig.Parameters[i].Type)
				if wantT != t {
					r, t = g.coerceValue(r, t, wantT)
				}
			}
		}
		argRegs = append(argRegs, r)
		argTypes = append(argTypes, t)
	}

	retType := "i64"
	if multiTypes := g.multiRetTypes[funcName]; len(multiTypes) > 0 {
		// Multi-return function: returns a struct.
		retType = fmt.Sprintf("%%__ret_%s", funcName)
	} else if sig != nil && sig.ReturnType != nil {
		retType = g.llvmTypeOfExpr(sig.ReturnType)
	} else if sig != nil {
		retType = "void"
	}

	var argList []string
	for i, r := range argRegs {
		t := argTypes[i]
		if t == variantT {
			// v0.6.6: a Variant box's real IR type is ptr (the "variant"
			// pseudo-type is codegen-only). Normalize it so bare calls like
			// `Has(m['key'])` emit `call i64 @Has(ptr %x)` instead of the
			// invalid `call i64 @Has(variant %x)`.
			t = "ptr"
		}
		// v0.6.10: var output param — pass the argument's ADDRESS (alloca
		// pointer), not its value. The callee's var param dereferences it.
		if sig != nil && i < len(sig.Parameters) && sig.Parameters[i].IsVar {
			var addr string
			if ai, ok := argAllocas[i]; ok {
				addr = ai
			} else {
				// no pre-reserved alloca: allocate a slot, store the value, pass its address
				slot := g.tmp()
				g.line(fmt.Sprintf("  %s = alloca %s, align 8", slot, t))
				g.line(fmt.Sprintf("  store %s %s, ptr %s", t, r, slot))
				addr = slot
			}
			argList = append(argList, "ptr "+addr)
			continue
		}
		argList = append(argList, t+" "+r)
	}
	calleeSym := g.calleeSymbol(funcName)
	if retType == "void" {
		g.line(fmt.Sprintf("  call void @%s(%s)", calleeSym, strings.Join(argList, ", ")))
		return "0", "void", nil
	}
	result := g.tmp()
	g.line(fmt.Sprintf("  %s = call %s @%s(%s)", result, retType, calleeSym, strings.Join(argList, ", ")))
	return result, retType, nil
}

// coerceValue converts a value register from one LLVM type to another,
// emitting the appropriate cast instruction. Used when an argument's
// evaluated type doesn't match the declared parameter type (e.g. an integer
// literal passed to a Real parameter).
func (g *Generator) coerceValue(reg, fromT, toT string) (string, string) {
	if fromT == toT {
		return reg, fromT
	}
	// v0.5.1: Variant→concrete unbox needs the Variant runtime.
	if fromT == variantT {
		g.needVariantRuntime = true
	}
	cast := g.tmp()
	switch {
	// v0.5.1: Variant→concrete unbox (dispatches on tag at runtime). Enables
	// `n := v` (Variant→Integer), `s := v`, and call-arg coercion. Without
	// this, a variant value stored into a concrete slot would type-mismatch.
	case fromT == variantT && toT == "i64":
		g.line(fmt.Sprintf("  %s = call i64 @__kylix_variant_as_int(ptr %s)", cast, reg))
		return cast, "i64"
	case fromT == variantT && toT == "double":
		g.line(fmt.Sprintf("  %s = call double @__kylix_variant_as_double(ptr %s)", cast, reg))
		return cast, "double"
	case fromT == variantT && toT == "ptr":
		g.line(fmt.Sprintf("  %s = call ptr @__kylix_variant_as_str(ptr %s)", cast, reg))
		return cast, "ptr"
	case fromT == variantT && toT == "i1":
		g.line(fmt.Sprintf("  %s = call i1 @__kylix_variant_as_bool(ptr %s)", cast, reg))
		return cast, "i1"
	case fromT == "i64" && toT == "double":
		g.line(fmt.Sprintf("  %s = sitofp i64 %s to double", cast, reg))
		return cast, "double"
	case fromT == "double" && toT == "i64":
		g.line(fmt.Sprintf("  %s = fptosi double %s to i64", cast, reg))
		return cast, "i64"
	case fromT == "i1" && toT == "i64":
		g.line(fmt.Sprintf("  %s = zext i1 %s to i64", cast, reg))
		return cast, "i64"
	case fromT == "i64" && toT == "i1":
		g.line(fmt.Sprintf("  %s = icmp ne i64 %s, 0", cast, reg))
		return cast, "i1"
	default:
		// No known conversion (e.g. ptr↔i64 for class/interface args) — pass
		// through unchanged rather than emitting an invalid cast.
		return reg, fromT
	}
}

// emitWriteLn generates a puts() or printf() call for WriteLn.
func (g *Generator) emitWriteLn(arg ast.Expression) (string, string, error) {
	v, t, err := g.emitExpr(arg)
	if err != nil {
		return "", "", err
	}

	switch t {
	case "variant":
		// v0.5.0: Variant box — dispatch to the runtime println (tag-aware).
		return g.emitVariantPrint(v, true)
	case "ptr":
		// puts() prints the string + newline
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 @puts(ptr noundef %s)", r, v))
		return "0", "void", nil
	case "i64":
		// printf("%lld\n", n)
		fmtReg := g.addString("%lld\n")
		fmtPtr := g.ptrTo(fmtReg, len("%lld\n")+1)
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 (ptr, ...) @printf(ptr noundef %s, i64 %s)", r, fmtPtr, v))
		return "0", "void", nil
	case "double":
		fmtReg := g.addString("%.15g\n")
		fmtPtr := g.ptrTo(fmtReg, len("%.15g\n")+1)
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 (ptr, ...) @printf(ptr noundef %s, double %s)", r, fmtPtr, v))
		return "0", "void", nil
	case "i1":
		// Print "true" or "false"
		trueReg := g.addString("true\n")
		falseReg := g.addString("false\n")
		truePtr := g.ptrTo(trueReg, len("true\n")+1)
		falsePtr := g.ptrTo(falseReg, len("false\n")+1)
		selected := g.tmp()
		g.line(fmt.Sprintf("  %s = select i1 %s, ptr %s, ptr %s", selected, v, truePtr, falsePtr))
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 @puts(ptr noundef %s)", r, selected))
		return "0", "void", nil
	default:
		fmtReg := g.addString("%lld\n")
		fmtPtr := g.ptrTo(fmtReg, len("%lld\n")+1)
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 (ptr, ...) @printf(ptr noundef %s, i64 %s)", r, fmtPtr, v))
		return "0", "void", nil
	}
}

// emitWrite generates a printf call without newline.
func (g *Generator) emitWrite(arg ast.Expression) (string, string, error) {
	v, t, err := g.emitExpr(arg)
	if err != nil {
		return "", "", err
	}
	switch t {
	case "variant":
		// v0.5.0: Variant box — dispatch to the runtime print (no newline).
		return g.emitVariantPrint(v, false)
	case "ptr":
		fmtReg := g.addString("%s")
		fmtPtr := g.ptrTo(fmtReg, len("%s")+1)
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 (ptr, ...) @printf(ptr noundef %s, ptr %s)", r, fmtPtr, v))
		return "0", "void", nil
	default:
		fmtReg := g.addString("%lld")
		fmtPtr := g.ptrTo(fmtReg, len("%lld")+1)
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = call i32 (ptr, ...) @printf(ptr noundef %s, i64 %s)", r, fmtPtr, v))
		return "0", "void", nil
	}
}

// emitIntToStr converts i64 to ptr via snprintf.
func (g *Generator) emitIntToStr(arg ast.Expression) (string, string, error) {
	v, vt, err := g.emitExpr(arg)
	if err != nil {
		return "", "", err
	}
	// v0.6.9: `IntToStr(m['user']['age'])` — a Variant box must be unboxed to
	// i64 (as_int) before snprintf %lld, otherwise the box ptr is passed as the
	// i64 argument → llc type error.
	if vt == variantT {
		v, _ = g.coerceValue(v, vt, "i64")
	}
	// Allocate 24 bytes on stack for the number string
	buf := g.tmp()
	g.line(fmt.Sprintf("  %s = alloca [24 x i8], align 1", buf))
	bufPtr := g.tmp()
	g.line(fmt.Sprintf("  %s = getelementptr inbounds [24 x i8], ptr %s, i64 0, i64 0", bufPtr, buf))
	fmtReg := g.addString("%lld")
	fmtPtr := g.ptrTo(fmtReg, len("%lld")+1)
	r := g.tmp()
	g.line(fmt.Sprintf("  %s = call i32 (ptr, i64, ptr, ...) @snprintf(ptr noundef %s, i64 24, ptr noundef %s, i64 %s)",
		r, bufPtr, fmtPtr, v))
	return bufPtr, "ptr", nil
}

// emitFloatToStr converts double to ptr via snprintf("%.17g") — round-trip
// precision, the closest LLVM analogue to Go's fmt.Sprintf("%v"). v0.6.1.
func (g *Generator) emitFloatToStr(arg ast.Expression) (string, string, error) {
	v, vt, err := g.emitExpr(arg)
	if err != nil {
		return "", "", err
	}
	// v0.6.9: unbox a Variant arg (as_double) for the %g snprintf.
	if vt == variantT {
		v, _ = g.coerceValue(v, vt, "double")
	}
	buf := g.tmp()
	g.line(fmt.Sprintf("  %s = alloca [40 x i8], align 1", buf))
	bufPtr := g.tmp()
	g.line(fmt.Sprintf("  %s = getelementptr inbounds [40 x i8], ptr %s, i64 0, i64 0", bufPtr, buf))
	fmtReg := g.addString("%.17g")
	fmtPtr := g.ptrTo(fmtReg, len("%.17g")+1)
	r := g.tmp()
	g.line(fmt.Sprintf("  %s = call i32 (ptr, i64, ptr, ...) @snprintf(ptr noundef %s, i64 40, ptr noundef %s, double %s)",
		r, bufPtr, fmtPtr, v))
	return bufPtr, "ptr", nil
}

// emitLength returns the length of a string via strlen.
// emitAppend lowers `append(slice, elem)` → new {ptr,len,cap} slice struct.
// Conservative: allocates a new buffer of len+1, copies the old data, stores
// the new element, returns a fresh slice (cap=len+1). Correct but not optimal.
// v0.5.4.
func (g *Generator) emitAppend(sliceArg, elemArg ast.Expression) (string, string, error) {
	sliceVal, _, err := g.emitExpr(sliceArg)
	if err != nil {
		return "", "", err
	}
	elemReg, elemT, err := g.emitExpr(elemArg)
	if err != nil {
		return "", "", err
	}
	// Coerce Kylix class-name element type to ptr.
	if _, isClass := g.classes[elemT]; isClass {
		elemT = "ptr"
	}
	// Extract data/len from the slice struct (SSA value).
	dataPtr := g.tmp()
	g.line(fmt.Sprintf("  %s = extractvalue { ptr, i64, i64 } %s, 0", dataPtr, sliceVal))
	oldLen := g.tmp()
	g.line(fmt.Sprintf("  %s = extractvalue { ptr, i64, i64 } %s, 1", oldLen, sliceVal))
	newLen := g.tmp()
	g.line(fmt.Sprintf("  %s = add i64 %s, 1", newLen, oldLen))
	// Element size: ptr/i64 = 8 bytes.
	elemSize := int64(8)
	newSize := g.tmp()
	g.line(fmt.Sprintf("  %s = mul i64 %s, %d", newSize, newLen, elemSize))
	newData := g.tmp()
	g.line(fmt.Sprintf("  %s = %s", newData, g.mallocCall(newSize)))
	// memcpy old data (oldLen * elemSize bytes) if oldLen > 0.
	oldBytes := g.tmp()
	g.line(fmt.Sprintf("  %s = mul i64 %s, %d", oldBytes, oldLen, elemSize))
	g.needMemcpy = true
	g.line(fmt.Sprintf("  call ptr @memcpy(ptr %s, ptr %s, i64 %s)", newData, dataPtr, oldBytes))
	// Store the new element at index oldLen.
	elemSlot := g.tmp()
	g.line(fmt.Sprintf("  %s = getelementptr inbounds %s, ptr %s, i64 %s", elemSlot, elemT, newData, oldLen))
	g.line(fmt.Sprintf("  store %s %s, ptr %s", elemT, elemReg, elemSlot))
	// Build new slice struct.
	s1 := g.tmp()
	g.line(fmt.Sprintf("  %s = insertvalue { ptr, i64, i64 } undef, ptr %s, 0", s1, newData))
	s2 := g.tmp()
	g.line(fmt.Sprintf("  %s = insertvalue { ptr, i64, i64 } %s, i64 %s, 1", s2, s1, newLen))
	s3 := g.tmp()
	g.line(fmt.Sprintf("  %s = insertvalue { ptr, i64, i64 } %s, i64 %s, 2", s3, s2, newLen))
	return s3, "{ ptr, i64, i64 }", nil
}

func (g *Generator) emitLength(arg ast.Expression) (string, string, error) {
	v, t, err := g.emitExpr(arg)
	if err != nil {
		return "", "", err
	}
	// v0.5.4: slice struct {ptr,len,cap} — extract the len field (index 1).
	if t == "{ ptr, i64, i64 }" {
		lenReg := g.tmp()
		g.line(fmt.Sprintf("  %s = extractvalue { ptr, i64, i64 } %s, 1", lenReg, v))
		return lenReg, "i64", nil
	}
	if t != "ptr" {
		// For non-strings, return 0
		r := g.tmp()
		g.line(fmt.Sprintf("  %s = add i64 0, 0 ; Length of non-string", r))
		return r, "i64", nil
	}
	r := g.tmp()
	g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr noundef %s)", r, v))
	return r, "i64", nil
}

// emitMember lowers obj.Field — field access on a class-typed receiver.
// Interface receivers don't currently expose fields directly.
func (g *Generator) emitWriteLnMulti(args []ast.Expression) (string, string, error) {
	const bufSize = 512
	buf := g.tmp()
	g.line(fmt.Sprintf("  %s = %s", buf, g.mallocCall(fmt.Sprintf("%d", bufSize))))
	g.line(fmt.Sprintf("  store i8 0, ptr %s", buf))

	ldFmt := g.addString("%ld")
	ldFmtPtr := g.ptrTo(ldFmt, 4)

	for i, arg := range args {
		// Insert a space between consecutive arguments (matching fmt.Println).
		if i > 0 {
			spaceStr := g.addString(" ")
			spacePtr := g.ptrTo(spaceStr, 2)
			g.line(fmt.Sprintf("  %s = call ptr @strcat(ptr %s, ptr %s)", g.tmp(), buf, spacePtr))
		}

		reg, t, err := g.emitExpr(arg)
		if err != nil {
			return "", "", err
		}
		switch t {
		case "variant":
			// v0.5.0: unbox the Variant to a string and strcat it.
			strReg := g.emitVariantAsStr(reg)
			g.line(fmt.Sprintf("  %s = call ptr @strcat(ptr %s, ptr %s)", g.tmp(), buf, strReg))
		case "ptr":
			g.line(fmt.Sprintf("  %s = call ptr @strcat(ptr %s, ptr %s)", g.tmp(), buf, reg))
		case "i64":
			pos := g.tmp()
			g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr %s)", pos, buf))
			dst := g.tmp()
			g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", dst, buf, pos))
			rest := g.tmp()
			g.line(fmt.Sprintf("  %s = sub i64 %d, %s", rest, bufSize, pos))
			g.line(fmt.Sprintf("  %s = call i32 (ptr, i64, ptr, ...) @snprintf(ptr %s, i64 %s, ptr %s, i64 %s)",
				g.tmp(), dst, rest, ldFmtPtr, reg))
		case "double":
			fFmt := g.addString("%.15g")
			fFmtPtr := g.ptrTo(fFmt, 6)
			pos := g.tmp()
			g.line(fmt.Sprintf("  %s = call i64 @strlen(ptr %s)", pos, buf))
			dst := g.tmp()
			g.line(fmt.Sprintf("  %s = getelementptr inbounds i8, ptr %s, i64 %s", dst, buf, pos))
			rest := g.tmp()
			g.line(fmt.Sprintf("  %s = sub i64 %d, %s", rest, bufSize, pos))
			g.line(fmt.Sprintf("  %s = call i32 (ptr, i64, ptr, ...) @snprintf(ptr %s, i64 %s, ptr %s, double %s)",
				g.tmp(), dst, rest, fFmtPtr, reg))
		case "i1":
			// Boolean: append "true" or "false" string
			trueStr := g.addString("true")
			falseStr := g.addString("false")
			truePtr := g.ptrTo(trueStr, 5)
			falsePtr := g.ptrTo(falseStr, 6)
			selected := g.tmp()
			g.line(fmt.Sprintf("  %s = select i1 %s, ptr %s, ptr %s", selected, reg, truePtr, falsePtr))
			g.line(fmt.Sprintf("  %s = call ptr @strcat(ptr %s, ptr %s)", g.tmp(), buf, selected))
		}
	}
	r := g.tmp()
	g.line(fmt.Sprintf("  %s = call i32 @puts(ptr noundef %s)", r, buf))
	return "0", "void", nil
}

// isTDateTimeReceiver checks if the expression is a TDateTime instance variable.
func (g *Generator) isTDateTimeReceiver(obj ast.Expression) bool {
	ident, ok := obj.(*ast.Identifier)
	if !ok {
		return false
	}
	t, ok := g.localTypes[ident.Value]
	return ok && t == "TDateTime"
}

// llvmFloatLit formats a float64 as an LLVM IR double constant. LLVM requires
// a decimal point in float literals ("1e+20", "3" are rejected); this adds one
// when missing while keeping the shortest round-trip form. v0.5.9.
func llvmFloatLit(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		return s + ".0"
	}
	if i := strings.IndexAny(s, "eE"); i >= 0 && !strings.Contains(s[:i], ".") {
		return s[:i] + ".0" + s[i:]
	}
	return s
}

// isVariantType reports whether a Kylix type expression is the Variant type
// (its LLVM representation is a boxed ptr, but callers must pass the box as-is,
// not coerce it to ptr via as_str). The parser produces *ast.VariantType for
// `Variant` in a parameter/return position (not *ast.Identifier). v0.6.3.
func isVariantType(expr ast.Expression) bool {
	if expr == nil {
		return false
	}
	return isVariantTypeName(typeExprName(expr))
}

// isVariantTypeName reports whether a Kylix *type name* (from typeExprName) is
// Variant. typeExprName yields "variant" for *ast.VariantType (TokenLiteral)
// and "Variant" for *ast.Identifier, so the match is case-insensitive. Used
// where only the name is recorded (closure/method param types) and the original
// AST is gone. v0.6.3.
func isVariantTypeName(name string) bool {
	return strings.EqualFold(name, "variant")
}
