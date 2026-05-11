package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func main() {
	projectRoot := "."
	if len(os.Args) > 1 {
		projectRoot = os.Args[1]
	}

	absRoot, err := filepath.Abs(projectRoot)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	issues := checkConsistency(absRoot)
	if len(issues) > 0 {
		fmt.Printf("Found %d issue(s):\n\n", len(issues))
		for i, issue := range issues {
			fmt.Printf("Issue #%d:\n", i+1)
			fmt.Printf("  File:      %s\n", issue.File)
			fmt.Printf("  Struct:    %s\n", issue.Struct)
			fmt.Printf("  Field:     %s\n", issue.Field)
			fmt.Printf("  Problem:   %s\n\n", issue.Problem)
		}
		os.Exit(1)
	}

	fmt.Println("All checks passed!")
	os.Exit(0)
}

type Issue struct {
	File    string
	Struct  string
	Field   string
	Problem string
}

func checkConsistency(projectRoot string) []Issue {
	var issues []Issue

	sqlFields := extractSQLFields(projectRoot)
	sqlFiles := extractSQLFiles(projectRoot)

	goFiles := []string{
		"internal/services/catalogwriteservice/internal/products/models/product.go",
		"internal/services/catalogwriteservice/internal/products/dtos/v1/product_dto.go",
		"internal/services/catalogwriteservice/internal/products/data/datamodels/product_data_model.go",
		"internal/services/catalogwriteservice/internal/products/features/creatingproduct/v1/events/integrationevents/product_created.go",
		"internal/services/catalogwriteservice/internal/products/features/updatingproduct/v1/events/integrationevents/product_updated.go",
	}

	productDtoFields := extractProductDtoFields(projectRoot)

	sqlFieldMap := make(map[string]bool)
	for _, f := range sqlFields {
		normalized := normalizeFieldName(f)
		if normalized != "deletedat" {
			sqlFieldMap[normalized] = true
		}
	}

	allGoFields := make(map[string]bool)

	for _, goFile := range goFiles {
		fullPath := filepath.Join(projectRoot, goFile)
		structs := extractStructFields(fullPath, productDtoFields)

		for structName, fields := range structs {
			goFieldMap := make(map[string]bool)
			for _, f := range fields {
				normalized := normalizeFieldName(f)
				if normalized != "deletedat" {
					goFieldMap[normalized] = true
					allGoFields[normalized] = true
				}
			}

			for _, sqlField := range sqlFields {
				normalizedSQL := normalizeFieldName(sqlField)
				if normalizedSQL == "deletedat" {
					continue
				}
				if !goFieldMap[normalizedSQL] {
					issues = append(issues, Issue{
						File:    goFile,
						Struct:  structName,
						Field:   sqlField,
						Problem: "Missing field in Go struct",
					})
				}
			}
		}
	}

	for _, sqlFile := range sqlFiles {
		fullSQLPath := filepath.Join(projectRoot, sqlFile)
		fileFields := extractSQLFieldsFromFile(fullSQLPath)
		fileFieldMap := make(map[string]bool)
		for _, f := range fileFields {
			normalized := normalizeFieldName(f)
			if normalized != "deletedat" && normalized != "id" {
				fileFieldMap[normalized] = true
			}
		}

		for goField := range allGoFields {
			if goField == "id" {
				continue
			}
			if !fileFieldMap[goField] {
				issues = append(issues, Issue{
					File:    sqlFile,
					Struct:  "SQL Migration",
					Field:   goField,
					Problem: "Missing field in SQL migration",
				})
			}
		}
	}

	return issues
}

func extractSQLFields(projectRoot string) []string {
	allFields := make(map[string]bool)

	migrationDirs := []string{
		"internal/services/catalogwriteservice/db/migrations/go-migrate",
		"internal/services/catalogwriteservice/db/migrations/goose",
		"internal/services/catalogwriteservice/db/migrations/atlas",
	}

	for _, dir := range migrationDirs {
		fullPath := filepath.Join(projectRoot, dir)
		fields := extractSQLFieldsFromDir(fullPath)
		for _, field := range fields {
			allFields[field] = true
		}
	}

	result := make([]string, 0, len(allFields))
	for field := range allFields {
		result = append(result, field)
	}
	sort.Strings(result)

	return result
}

func extractSQLFiles(projectRoot string) []string {
	var sqlFiles []string

	migrationDirs := []string{
		"internal/services/catalogwriteservice/db/migrations/go-migrate",
		"internal/services/catalogwriteservice/db/migrations/goose",
		"internal/services/catalogwriteservice/db/migrations/atlas",
	}

	for _, dir := range migrationDirs {
		fullPath := filepath.Join(projectRoot, dir)
		_ = filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			if strings.HasSuffix(path, ".sql") {
				if strings.Contains(path, "enable_uuid_extension") ||
					strings.Contains(path, "schema.sql") ||
					strings.HasSuffix(path, ".down.sql") {
					return nil
				}

				fileFields := extractSQLFieldsFromFile(path)
				if len(fileFields) > 0 {
					relPath, _ := filepath.Rel(projectRoot, path)
					sqlFiles = append(sqlFiles, relPath)
				}
			}
			return nil
		})
	}

	return sqlFiles
}

func extractSQLFieldsFromDir(dir string) []string {
	fields := make(map[string]bool)

	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".sql") {
			fileFields := extractSQLFieldsFromFile(path)
			for _, field := range fileFields {
				fields[field] = true
			}
		}
		return nil
	})

	result := make([]string, 0, len(fields))
	for field := range fields {
		result = append(result, field)
	}
	sort.Strings(result)

	return result
}

func extractSQLFieldsFromFile(path string) []string {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	fields := make(map[string]bool)
	tableContent := extractCreateTableContent(string(content))
	if tableContent == "" {
		return nil
	}

	fieldDefs := splitFieldDefinitions(tableContent)

	for _, fieldDef := range fieldDefs {
		fieldDef = strings.TrimSpace(fieldDef)
		if strings.HasPrefix(strings.ToUpper(fieldDef), "CONSTRAINT") ||
			strings.HasPrefix(strings.ToUpper(fieldDef), "PRIMARY") ||
			strings.HasPrefix(strings.ToUpper(fieldDef), "UNIQUE") ||
			strings.HasPrefix(strings.ToUpper(fieldDef), "FOREIGN") ||
			strings.HasPrefix(strings.ToUpper(fieldDef), "CHECK") {
			continue
		}

		fieldMatch := regexp.MustCompile(`^["']?(\w+)["']?`).FindStringSubmatch(fieldDef)
		if len(fieldMatch) > 1 {
			fieldName := strings.ToLower(fieldMatch[1])
			if fieldName != "id" {
				fields[fieldName] = true
			}
		}
	}

	result := make([]string, 0, len(fields))
	for field := range fields {
		result = append(result, field)
	}
	sort.Strings(result)

	return result
}

func extractCreateTableContent(sql string) string {
	createTableRe := regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?["']?\w+["']?\s*\(`)
	match := createTableRe.FindStringIndex(sql)
	if match == nil {
		return ""
	}

	start := match[1]
	depth := 1
	for i := start; i < len(sql); i++ {
		if sql[i] == '(' {
			depth++
		} else if sql[i] == ')' {
			depth--
			if depth == 0 {
				return sql[start:i]
			}
		}
	}

	return ""
}

func splitFieldDefinitions(content string) []string {
	var fields []string
	var current strings.Builder
	depth := 0
	inString := false
	var quoteChar byte

	for i := 0; i < len(content); i++ {
		char := content[i]
		if !inString && (char == '"' || char == '\'') {
			inString = true
			quoteChar = char
		} else if inString && char == quoteChar {
			inString = false
		} else if !inString {
			if char == '(' {
				depth++
			} else if char == ')' {
				depth--
			} else if char == ',' && depth == 0 {
				fields = append(fields, current.String())
				current.Reset()
				continue
			}
		}
		current.WriteByte(char)
	}

	if current.Len() > 0 {
		fields = append(fields, current.String())
	}

	return fields
}

func extractProductDtoFields(projectRoot string) []string {
	dtoPath := filepath.Join(projectRoot, "internal/services/catalogwriteservice/internal/products/dtos/v1/product_dto.go")
	structs := extractStructFields(dtoPath, nil)
	if fields, exists := structs["ProductDto"]; exists {
		return fields
	}
	return nil
}

func extractStructFields(path string, productDtoFields []string) map[string][]string {
	result := make(map[string][]string)

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, path, nil, parser.AllErrors)
	if err != nil {
		return result
	}

	ast.Inspect(node, func(n ast.Node) bool {
		typeSpec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}

		structType, ok := typeSpec.Type.(*ast.StructType)
		if !ok {
			return true
		}

		fields := []string{}
		embedsProductDto := false

		for _, field := range structType.Fields.List {
			if len(field.Names) > 0 {
				for _, name := range field.Names {
					fields = append(fields, name.Name)
				}
			} else {
				typeStr := getTypeString(field.Type)
				if strings.Contains(typeStr, "ProductDto") {
					embedsProductDto = true
				}
			}
		}

		if embedsProductDto && len(productDtoFields) > 0 {
			fields = append(fields, productDtoFields...)
		}

		result[typeSpec.Name.Name] = fields
		return true
	})

	return result
}

func getTypeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return getTypeString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + getTypeString(t.X)
	default:
		return ""
	}
}

func normalizeFieldName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, "_", "")
	name = strings.ReplaceAll(name, "-", "")
	return name
}
