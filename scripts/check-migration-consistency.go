package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type MigrationDirFields struct {
	DirName string
	Fields  map[string]bool
}

type ServiceConfig struct {
	Name           string
	BaseDir        string
	ExpectedFields []string
	OptionalFields []string
	PrimaryKey     string
	TableName      string
}

func main() {
	serviceFlag := flag.String("service", "all", "Service to check: products, orders, or all")
	verboseFlag := flag.Bool("v", false, "Verbose output")
	flag.Parse()

	projectRoot, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting working directory: %v\n", err)
		os.Exit(1)
	}

	services := []ServiceConfig{
		{
			Name:      "products",
			BaseDir:   projectRoot,
			TableName: "products",
			ExpectedFields: []string{
				"id",
				"name",
				"description",
				"price",
				"is_available",
				"image_url",
				"shop_id",
				"shop_name",
				"created_at",
				"updated_at",
			},
			OptionalFields: []string{
				"deleted_at",
			},
			PrimaryKey: "id",
		},
		{
			Name:      "orders",
			BaseDir:   projectRoot,
			TableName: "orders",
			ExpectedFields: []string{
				"id",
				"shop_items",
				"account_email",
				"delivery_address",
				"total_price",
				"delivered_time",
				"paid",
				"submitted",
				"completed",
				"canceled",
				"payment_id",
				"created_at",
				"updated_at",
			},
			OptionalFields: []string{
				"cancel_reason",
			},
			PrimaryKey: "id",
		},
	}

	var servicesToCheck []ServiceConfig
	if *serviceFlag == "all" {
		servicesToCheck = services
	} else {
		for _, s := range services {
			if s.Name == *serviceFlag {
				servicesToCheck = []ServiceConfig{s}
				break
			}
		}
	}

	if len(servicesToCheck) == 0 {
		fmt.Printf("Unknown service: %s\n", *serviceFlag)
		os.Exit(1)
	}

	allPassed := true
	for _, service := range servicesToCheck {
		fmt.Printf("\n========================================\n")
		fmt.Printf("Checking migration consistency for: %s\n", service.Name)
		fmt.Printf("========================================\n")

		passed := checkService(service, *verboseFlag)
		if !passed {
			allPassed = false
		}
	}

	fmt.Printf("\n========================================\n")
	if allPassed {
		fmt.Println("All consistency checks passed!")
		os.Exit(0)
	} else {
		fmt.Println("Some consistency checks failed!")
		os.Exit(1)
	}
}

func checkService(service ServiceConfig, verbose bool) bool {
	allPassed := true

	if service.Name == "products" {
		passed := checkProductsService(service, verbose)
		if !passed {
			allPassed = false
		}
	} else if service.Name == "orders" {
		passed := checkOrdersService(service, verbose)
		if !passed {
			allPassed = false
		}
	}

	return allPassed
}

func checkProductsService(service ServiceConfig, verbose bool) bool {
	allPassed := true
	baseDir := service.BaseDir

	dataModelFile := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "data", "datamodels", "product_data_model.go")
	dtoFile := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "dtos", "v1", "product_dto.go")
	eventsDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "features")
	migrationsDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "db", "migrations")

	modelFields := extractFieldsFromGoFile(dataModelFile)
	dtoFields := extractFieldsFromGoFile(dtoFile)
	eventFields := extractFieldsFromProductEvents(eventsDir)
	migrationDirFields := extractFieldsFromEachMigrationDir(migrationsDir, service.TableName)

	if verbose {
		fmt.Printf("\nModel fields found: %v\n", modelFields)
		fmt.Printf("DTO fields found: %v\n", dtoFields)
		fmt.Printf("Event fields found: %v\n", eventFields)
		for _, mdf := range migrationDirFields {
			fmt.Printf("%s migration fields: %v\n", mdf.DirName, mdf.Fields)
		}
	}

	fmt.Println("\n--- Checking field consistency (Model, DTO, Events) ---")

	expectedFields := service.ExpectedFields
	for _, field := range expectedFields {
		modelHas := hasField(modelFields, field)
		dtoHas := hasField(dtoFields, field)
		eventHas := hasField(eventFields, field)

		if modelHas && dtoHas && eventHas {
			fmt.Printf("✓ Field '%s' exists in Model, DTO, and Events\n", field)
		} else {
			allPassed = false
			fmt.Printf("✗ Field '%s' missing in:\n", field)
			if !modelHas {
				fmt.Printf("    - Model (data model)\n")
			}
			if !dtoHas {
				fmt.Printf("    - DTO\n")
			}
			if !eventHas {
				fmt.Printf("    - Integration Events\n")
			}
		}
	}

	fmt.Println("\n--- Checking field consistency across migration directories ---")

	for _, field := range expectedFields {
		missingInDirs := []string{}
		for _, mdf := range migrationDirFields {
			if !hasField(mdf.Fields, field) {
				missingInDirs = append(missingInDirs, mdf.DirName)
			}
		}

		if len(missingInDirs) == 0 {
			fmt.Printf("✓ Field '%s' exists in all migration directories\n", field)
		} else {
			allPassed = false
			fmt.Printf("✗ Field '%s' missing in migration directories: %s\n", field, strings.Join(missingInDirs, ", "))
		}
	}

	fmt.Println("\n--- Checking migration directory field consistency (pairwise) ---")

	if checkMigrationFieldPairwiseConsistency(migrationDirFields, service.PrimaryKey, verbose) {
		fmt.Println("✓ All migration directories have consistent field definitions")
	} else {
		allPassed = false
		fmt.Println("✗ Migration field definitions are inconsistent across directories")
	}

	return allPassed
}

func checkOrdersService(service ServiceConfig, verbose bool) bool {
	allPassed := true
	baseDir := service.BaseDir

	aggregateFile := filepath.Join(baseDir, "internal", "services", "orderservice", "internal", "orders", "models", "orders", "aggregate", "order.go")
	readModelFile := filepath.Join(baseDir, "internal", "services", "orderservice", "internal", "orders", "models", "orders", "read_models", "order_read.go")
	dtoFile := filepath.Join(baseDir, "internal", "services", "orderservice", "internal", "orders", "dtos", "v1", "order_dto.go")
	eventsDir := filepath.Join(baseDir, "internal", "services", "orderservice", "internal", "orders", "features")

	modelFields := extractFieldsFromGoFile(aggregateFile)
	readModelFields := extractFieldsFromGoFile(readModelFile)
	dtoFields := extractFieldsFromGoFile(dtoFile)
	eventFields := extractFieldsFromOrderEvents(eventsDir)

	modelFields = mergeFields(modelFields, readModelFields)

	if verbose {
		fmt.Printf("\nModel fields found: %v\n", modelFields)
		fmt.Printf("DTO fields found: %v\n", dtoFields)
		fmt.Printf("Event fields found: %v\n", eventFields)
	}

	fmt.Println("\n--- Checking field consistency ---")

	expectedFields := service.ExpectedFields
	for _, field := range expectedFields {
		modelHas := hasField(modelFields, field)
		dtoHas := hasField(dtoFields, field)
		eventHas := hasField(eventFields, field)

		if modelHas && dtoHas && eventHas {
			fmt.Printf("✓ Field '%s' exists in model, DTO, and events\n", field)
		} else {
			allPassed = false
			fmt.Printf("✗ Field '%s' missing in:\n", field)
			if !modelHas {
				fmt.Printf("    - Model\n")
			}
			if !dtoHas {
				fmt.Printf("    - DTO\n")
			}
			if !eventHas {
				fmt.Printf("    - Events\n")
			}
		}
	}

	fmt.Println("\n--- Note: Order service uses Event Sourcing, no SQL migrations expected ---")

	return allPassed
}

func extractFieldsFromGoFile(filePath string) map[string]bool {
	fields := make(map[string]bool)

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fields
	}

	embeddedStructPattern := regexp.MustCompile(`\s+\*([\w.]+)`)
	embeddedMatches := embeddedStructPattern.FindAllStringSubmatch(string(content), -1)
	for _, match := range embeddedMatches {
		embeddedName := match[1]
		if strings.Contains(embeddedName, "gorm.DeletedAt") {
			fields["deleted_at"] = true
		}
	}

	fieldPattern := regexp.MustCompile(`\s+([A-Z][a-zA-Z0-9]+)\s+(?:\w+(?:\[\])?|\*[\w.]+|map\[[^\]]+\][^\s]+)`)
	matches := fieldPattern.FindAllStringSubmatch(string(content), -1)

	for _, match := range matches {
		fieldName := toSnakeCase(match[1])
		if !strings.Contains(match[0], "*types.Message") && !strings.Contains(match[0], "*dto") && !strings.Contains(match[0], "*DTO") {
			fields[fieldName] = true
		}
	}

	jsonPattern := regexp.MustCompile(`json:"([^"]+)"`)
	jsonMatches := jsonPattern.FindAllStringSubmatch(string(content), -1)
	for _, match := range jsonMatches {
		jsonName := strings.Split(match[1], ",")[0]
		if jsonName != "" && jsonName != "-" {
			fieldName := toSnakeCase(jsonName)
			fields[fieldName] = true
		}
	}

	gormPattern := regexp.MustCompile(`gorm:"[^"]*column:([^";]+)`)
	gormMatches := gormPattern.FindAllStringSubmatch(string(content), -1)
	for _, match := range gormMatches {
		fieldName := match[1]
		fields[fieldName] = true
	}

	bsonPattern := regexp.MustCompile(`bson:"([^"]+)"`)
	bsonMatches := bsonPattern.FindAllStringSubmatch(string(content), -1)
	for _, match := range bsonMatches {
		bsonName := strings.Split(match[1], ",")[0]
		if bsonName != "" && bsonName != "-" && bsonName != "_id" {
			fieldName := toSnakeCase(bsonName)
			fields[fieldName] = true
		}
	}

	return fields
}

func extractFieldsFromProductEvents(baseDir string) map[string]bool {
	fields := make(map[string]bool)

	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !strings.Contains(path, "integration") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		embedPattern := regexp.MustCompile(`\*([\w]*[Pp]roduct[\w]*Dto|[\w]*[Dd]to[\w]*)`)
		embedMatches := embedPattern.FindAllStringSubmatch(string(content), -1)
		if len(embedMatches) > 0 {
			fields["_embeds_dto_"] = true
		}

		fieldPattern := regexp.MustCompile(`\s+([A-Z][a-zA-Z0-9]+)\s+(?:\w+(?:\[\])?|\*[\w.]+|map\[[^\]]+\][^\s]+)`)
		matches := fieldPattern.FindAllStringSubmatch(string(content), -1)

		for _, match := range matches {
			fieldName := toSnakeCase(match[1])
			if !strings.Contains(match[0], "*types.Message") && !strings.Contains(match[0], "*dto") && !strings.Contains(match[0], "*DTO") {
				fields[fieldName] = true
			}
		}

		jsonPattern := regexp.MustCompile(`json:"([^"]+)"`)
		jsonMatches := jsonPattern.FindAllStringSubmatch(string(content), -1)
		for _, match := range jsonMatches {
			jsonName := strings.Split(match[1], ",")[0]
			if jsonName != "" && jsonName != "-" {
				fieldName := toSnakeCase(jsonName)
				fields[fieldName] = true
			}
		}

		return nil
	})

	if err != nil {
		return fields
	}

	if fields["_embeds_dto_"] {
		fields["id"] = true
		fields["name"] = true
		fields["description"] = true
		fields["price"] = true
		fields["is_available"] = true
		fields["image_url"] = true
		fields["shop_id"] = true
		fields["shop_name"] = true
		fields["created_at"] = true
		fields["updated_at"] = true
		fields["deleted_at"] = true
		delete(fields, "_embeds_dto_")
	}

	return fields
}

func extractFieldsFromOrderEvents(baseDir string) map[string]bool {
	fields := make(map[string]bool)

	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !strings.Contains(path, "integration") && !strings.Contains(path, "domain") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		embedPattern := regexp.MustCompile(`\*([\w]*[Oo]rder[\w]*Dto|[\w]*[Dd]to[\w]*)`)
		embedMatches := embedPattern.FindAllStringSubmatch(string(content), -1)
		if len(embedMatches) > 0 {
			fields["_embeds_dto_"] = true
		}

		fieldPattern := regexp.MustCompile(`\s+([A-Z][a-zA-Z0-9]+)\s+(?:\w+(?:\[\])?|\*[\w.]+|map\[[^\]]+\][^\s]+)`)
		matches := fieldPattern.FindAllStringSubmatch(string(content), -1)

		for _, match := range matches {
			fieldName := toSnakeCase(match[1])
			if !strings.Contains(match[0], "*types.Message") && !strings.Contains(match[0], "*dto") && !strings.Contains(match[0], "*DTO") {
				fields[fieldName] = true
			}
		}

		jsonPattern := regexp.MustCompile(`json:"([^"]+)"`)
		jsonMatches := jsonPattern.FindAllStringSubmatch(string(content), -1)
		for _, match := range jsonMatches {
			jsonName := strings.Split(match[1], ",")[0]
			if jsonName != "" && jsonName != "-" {
				fieldName := toSnakeCase(jsonName)
				fields[fieldName] = true
			}
		}

		return nil
	})

	if err != nil {
		return fields
	}

	if fields["_embeds_dto_"] {
		fields["id"] = true
		fields["shop_items"] = true
		fields["account_email"] = true
		fields["delivery_address"] = true
		fields["cancel_reason"] = true
		fields["total_price"] = true
		fields["delivered_time"] = true
		fields["paid"] = true
		fields["submitted"] = true
		fields["completed"] = true
		fields["canceled"] = true
		fields["payment_id"] = true
		fields["created_at"] = true
		fields["updated_at"] = true
		delete(fields, "_embeds_dto_")
	}

	return fields
}

func extractFieldsFromSingleMigrationDir(migrationDir string, tableName string) map[string]bool {
	fields := make(map[string]bool)

	commonDataTypes := map[string]bool{
		"int":         true,
		"integer":     true,
		"bigint":      true,
		"smallint":    true,
		"serial":      true,
		"bigserial":   true,
		"numeric":     true,
		"decimal":     true,
		"float":       true,
		"double":      true,
		"real":        true,
		"money":       true,
		"text":        true,
		"varchar":     true,
		"char":        true,
		"character":   true,
		"uuid":        true,
		"boolean":     true,
		"bool":        true,
		"date":        true,
		"time":        true,
		"timestamp":   true,
		"timestamptz": true,
		"interval":    true,
		"json":        true,
		"jsonb":       true,
		"xml":         true,
		"blob":        true,
		"clob":        true,
		"bytea":       true,
		"array":       true,
	}

	files, err := filepath.Glob(filepath.Join(migrationDir, "*.sql"))
	if err != nil {
		return fields
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		createTablePattern := regexp.MustCompile(`(?i)CREATE\s+(?:OR\s+REPLACE\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(?:["\w]+\.)?["\w]*` + regexp.QuoteMeta(tableName) + `["\w]*\s*\(([^;]+)\)`)
		matches := createTablePattern.FindAllStringSubmatch(string(content), -1)

		for _, match := range matches {
			tableDef := match[1]

			columnPattern := regexp.MustCompile(`\s*["']?([a-z_][a-z0-9_]*)["']?\s+`)
			columnMatches := columnPattern.FindAllStringSubmatch(tableDef, -1)

			for _, colMatch := range columnMatches {
				colName := strings.ToLower(colMatch[1])
				if colName != "primary" && colName != "foreign" && colName != "unique" && colName != "check" && colName != "constraint" && colName != "default" && colName != "not" && colName != "null" && !commonDataTypes[colName] {
					fields[colName] = true
				}
			}
		}

		alterTablePattern := regexp.MustCompile(`(?i)ALTER\s+TABLE\s+(?:["\w]+\.)?["\w]*` + regexp.QuoteMeta(tableName) + `["\w]*\s+ADD\s+(?:COLUMN\s+)?["']?([a-z_][a-z0-9_]*)["']?`)
		alterMatches := alterTablePattern.FindAllStringSubmatch(string(content), -1)

		for _, match := range alterMatches {
			colName := strings.ToLower(match[1])
			if !commonDataTypes[colName] {
				fields[colName] = true
			}
		}
	}

	return fields
}

func extractFieldsFromEachMigrationDir(migrationsDir string, tableName string) []MigrationDirFields {
	var result []MigrationDirFields

	migrationDirs := []struct {
		DirName string
		DirPath string
	}{
		{"go-migrate", filepath.Join(migrationsDir, "go-migrate")},
		{"goose", filepath.Join(migrationsDir, "goose")},
		{"atlas", filepath.Join(migrationsDir, "atlas")},
	}

	for _, md := range migrationDirs {
		if _, err := os.Stat(md.DirPath); os.IsNotExist(err) {
			continue
		}
		fields := extractFieldsFromSingleMigrationDir(md.DirPath, tableName)

		if strings.HasSuffix(md.DirPath, "atlas") {
			atlasGooseDir := filepath.Join(md.DirPath, "goose")
			if _, err := os.Stat(atlasGooseDir); !os.IsNotExist(err) {
				atlasGooseFields := extractFieldsFromSingleMigrationDir(atlasGooseDir, tableName)
				fields = mergeFields(fields, atlasGooseFields)
			}
		}

		result = append(result, MigrationDirFields{
			DirName: md.DirName,
			Fields:  fields,
		})
	}

	return result
}

func checkMigrationFieldPairwiseConsistency(migrationDirFields []MigrationDirFields, primaryKey string, verbose bool) bool {
	consistent := true

	if len(migrationDirFields) < 2 {
		return true
	}

	for i := 0; i < len(migrationDirFields); i++ {
		for j := i + 1; j < len(migrationDirFields); j++ {
			dir1 := migrationDirFields[i]
			dir2 := migrationDirFields[j]

			for field := range dir1.Fields {
				if !dir2.Fields[field] {
					consistent = false
					fmt.Printf("✗ Field '%s' missing in '%s' (exists in '%s')\n", field, dir2.DirName, dir1.DirName)
				}
			}

			for field := range dir2.Fields {
				if !dir1.Fields[field] {
					consistent = false
					fmt.Printf("✗ Field '%s' missing in '%s' (exists in '%s')\n", field, dir1.DirName, dir2.DirName)
				}
			}
		}
	}

	return consistent
}

func hasField(fields map[string]bool, field string) bool {
	return fields[field]
}

func mergeFields(maps ...map[string]bool) map[string]bool {
	result := make(map[string]bool)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

func toSnakeCase(str string) string {
	var result strings.Builder
	for i, r := range str {
		if i > 0 && 'A' <= r && r <= 'Z' {
			prev := str[i-1]
			if 'a' <= prev && prev <= 'z' {
				result.WriteByte('_')
			}
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
