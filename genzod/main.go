// genzod prints zod schemas + inferred TS types for every exported struct in a
// Go package. Built for sqlc output on SQLite, so it only knows the types that
// path can produce, and it fails loudly on anything else.
//
//	go run . ../internal/db > ../web/src/schema.ts
//	go run . -o ../web/src/schema.ts ../internal/db
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

// time.Time always marshals as RFC 3339. Swap for z.coerce.date() if you want Dates.
const timeSchema = `z.string().datetime({ offset: true })`

// Plain identifiers.
var idents = map[string]string{
	"string": "z.string()", "bool": "z.boolean()", "any": "z.unknown()",
	"int": "z.number()", "int8": "z.number()", "int16": "z.number()", "int32": "z.number()", "int64": "z.number()",
	"uint": "z.number()", "uint8": "z.number()", "uint16": "z.number()", "uint32": "z.number()", "uint64": "z.number()",
	"float32": "z.number()", "float64": "z.number()",
}

// pkg.Type selectors that are a single value.
var selectors = map[string]string{
	"time.Time":       timeSchema,
	"json.RawMessage": "z.unknown()",
}

// sql.NullX marshal as {"<Field>": v, "Valid": bool} (no json tags on them).
// Use emit_pointers_for_null_types: true in sqlc.yaml to avoid these entirely.
var nullTypes = map[string][2]string{
	"sql.NullString":  {"String", "z.string()"},
	"sql.NullInt64":   {"Int64", "z.number()"},
	"sql.NullInt32":   {"Int32", "z.number()"},
	"sql.NullInt16":   {"Int16", "z.number()"},
	"sql.NullFloat64": {"Float64", "z.number()"},
	"sql.NullBool":    {"Bool", "z.boolean()"},
	"sql.NullTime":    {"Time", timeSchema},
}

var (
	local    = map[string]bool{} // exported struct names in the package
	curDeps  map[string]bool     // deps of the struct currently being converted
	structs  = map[string]*strct{}
	order    []string // source order, for deterministic output
	visiting = map[string]int{}
	out      strings.Builder
)

type field struct{ key, expr string }
type strct struct {
	name   string
	fields []field
	deps   []string
}

func zod(e ast.Expr) (string, error) {
	switch t := e.(type) {
	case *ast.Ident:
		if s, ok := idents[t.Name]; ok {
			return s, nil
		}
		if local[t.Name] {
			curDeps[t.Name] = true
			return t.Name + "Schema", nil
		}
	case *ast.StarExpr: // *T marshals as T or null
		in, err := zod(t.X)
		if err != nil {
			return "", err
		}
		return in + ".nullable()", nil
	case *ast.ArrayType:
		if t.Len != nil {
			return "", fmt.Errorf("fixed-size arrays unsupported")
		}
		if id, ok := t.Elt.(*ast.Ident); ok && (id.Name == "byte" || id.Name == "uint8") {
			return "z.string()", nil // []byte marshals as base64
		}
		in, err := zod(t.Elt)
		if err != nil {
			return "", err
		}
		return "z.array(" + in + ")", nil
	case *ast.MapType:
		if k, ok := t.Key.(*ast.Ident); !ok || k.Name != "string" {
			return "", fmt.Errorf("only map[string]T supported")
		}
		in, err := zod(t.Value)
		if err != nil {
			return "", err
		}
		return "z.record(z.string(), " + in + ")", nil
	case *ast.InterfaceType:
		return "z.unknown()", nil
	case *ast.SelectorExpr:
		if p, ok := t.X.(*ast.Ident); ok {
			key := p.Name + "." + t.Sel.Name
			if s, ok := selectors[key]; ok {
				return s, nil
			}
			if nt, ok := nullTypes[key]; ok {
				return fmt.Sprintf("z.object({ %s: %s, Valid: z.boolean() })", nt[0], nt[1]), nil
			}
		}
	}
	return "", fmt.Errorf("unsupported type %s", types(e))
}

func types(e ast.Expr) string {
	if s, ok := e.(*ast.SelectorExpr); ok {
		if p, ok := s.X.(*ast.Ident); ok {
			return p.Name + "." + s.Sel.Name
		}
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return fmt.Sprintf("%T", e)
}

func convert(name string, st *ast.StructType) *strct {
	s := &strct{name: name}
	curDeps = map[string]bool{}
	for _, fl := range st.Fields.List {
		if len(fl.Names) == 0 {
			log.Fatalf("%s: embedded fields unsupported", name)
		}
		for _, n := range fl.Names {
			if !n.IsExported() {
				continue
			}
			key, optional := n.Name, false
			if fl.Tag != nil {
				raw, _ := strconv.Unquote(fl.Tag.Value)
				parts := strings.Split(reflect.StructTag(raw).Get("json"), ",")
				if parts[0] == "-" && len(parts) == 1 {
					continue
				}
				if parts[0] != "" {
					key = parts[0]
				}
				for _, p := range parts[1:] {
					if p == "omitempty" {
						optional = true
					}
				}
			}
			expr, err := zod(fl.Type)
			if err != nil {
				log.Fatalf("%s.%s: %v", name, n.Name, err)
			}
			if optional {
				expr += ".optional()"
			}
			s.fields = append(s.fields, field{key, expr})
		}
	}
	for d := range curDeps {
		s.deps = append(s.deps, d)
	}
	return s
}

// emit writes deps first so every schema is defined before it's referenced.
func emit(name string) {
	switch visiting[name] {
	case 1:
		log.Fatalf("cycle through %s: needs z.lazy, not supported", name)
	case 2:
		return
	}
	visiting[name] = 1
	s := structs[name]
	for _, d := range s.deps {
		emit(d)
	}
	visiting[name] = 2

	fmt.Fprintf(&out, "export const %sSchema = z.object({\n", name)
	for _, f := range s.fields {
		fmt.Fprintf(&out, "  %s: %s,\n", quoteKey(f.key), f.expr)
	}
	fmt.Fprintf(&out, "});\nexport type %s = z.infer<typeof %sSchema>;\n\n", name, name)
}

func quoteKey(k string) string {
	for i, r := range k {
		ok := r == '_' || r == '$' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return strconv.Quote(k)
		}
	}
	return k
}

func main() {
	outPath := flag.String("o", "", "output file (default: stdout)")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: genzod [-o out.ts] <package dir>")
	}
	dir := flag.Arg(0)

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}
	fset := token.NewFileSet()
	type decl struct {
		name string
		st   *ast.StructType
	}
	var decls []decl
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, 0)
		if err != nil {
			log.Fatal(err)
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, sp := range gd.Specs {
				ts := sp.(*ast.TypeSpec)
				if st, ok := ts.Type.(*ast.StructType); ok && ts.Name.IsExported() {
					decls = append(decls, decl{ts.Name.Name, st})
					local[ts.Name.Name] = true
				}
			}
		}
	}

	for _, d := range decls {
		s := convert(d.name, d.st)
		if len(s.fields) == 0 { // e.g. sqlc's Queries struct (only an unexported db field)
			delete(local, d.name)
			continue
		}
		structs[d.name] = s
		order = append(order, d.name)
	}

	out.WriteString("// Code generated by genzod. DO NOT EDIT.\nimport { z } from \"zod\";\n\n")
	for _, name := range order {
		emit(name)
	}

	if *outPath == "" {
		fmt.Print(out.String())
		return
	}
	if err := os.WriteFile(*outPath, []byte(out.String()), 0o644); err != nil {
		log.Fatal(err)
	}
}
