//go:build unit
// +build unit

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckConsistency_AllFieldsPresent(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)

	issues := checkConsistency(tmpDir)

	assert.Empty(t, issues)
}

func TestCheckConsistency_MigrationDirMissingField(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_missing_sql_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)
	removeSQLField(tmpDir, "name")

	issues := checkConsistency(tmpDir)

	require.NotEmpty(t, issues, "SQL missing field should be detected")

	found := false
	for _, issue := range issues {
		if strings.Contains(issue.File, "go-migrate") &&
			strings.HasSuffix(issue.File, ".sql") &&
			issue.Struct == "SQL Migration" &&
			issue.Field == "name" {
			found = true
			break
		}
	}
	assert.True(t, found, "Should detect missing 'name' field in SQL migration file")
}

func TestCheckConsistency_ModelMissingField(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_missing_model_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)
	removeModelField(tmpDir, "Name")

	issues := checkConsistency(tmpDir)

	require.NotEmpty(t, issues)

	found := false
	for _, issue := range issues {
		if strings.Contains(issue.File, "models/product.go") &&
			issue.Struct == "Product" &&
			issue.Field == "name" {
			found = true
			break
		}
	}
	assert.True(t, found, "Should detect missing 'name' field in model")
}

func TestCheckConsistency_DtoMissingField(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_missing_dto_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)
	removeDtoField(tmpDir, "Price")

	issues := checkConsistency(tmpDir)

	require.NotEmpty(t, issues)

	found := false
	for _, issue := range issues {
		if strings.Contains(issue.File, "dtos/v1/product_dto.go") &&
			issue.Struct == "ProductDto" &&
			issue.Field == "price" {
			found = true
			break
		}
	}
	assert.True(t, found, "Should detect missing 'price' field in DTO")
}

func TestCheckConsistency_EventMissingField(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_missing_event_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)
	removeEventField(tmpDir, "Description")

	issues := checkConsistency(tmpDir)

	require.NotEmpty(t, issues)

	found := false
	for _, issue := range issues {
		if (strings.Contains(issue.File, "product_created.go") ||
			strings.Contains(issue.File, "product_updated.go")) &&
			issue.Field == "description" {
			found = true
			break
		}
	}
	assert.True(t, found, "Should detect missing 'description' field in event")
}

func TestMainFunction_PassesWhenAllFieldsPresent(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_main_pass_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)

	cmd := exec.Command("go", "run", ".", tmpDir)
	cmd.Dir = filepath.Join(tmpDir, "internal", "pkg", "migration", "checker")

	createCheckerInTemp(tmpDir)

	output, err := cmd.CombinedOutput()

	assert.NoError(t, err, "Command should succeed. Output: %s", string(output))
	assert.Contains(t, string(output), "All checks passed!")
}

func TestMainFunction_FailsWhenFieldMissing(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "migration_test_main_fail_*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	createCompleteTestStructure(tmpDir)
	removeModelField(tmpDir, "CreatedAt")

	createCheckerInTemp(tmpDir)

	cmd := exec.Command("go", "run", ".", tmpDir)
	cmd.Dir = filepath.Join(tmpDir, "internal", "pkg", "migration", "checker")

	output, err := cmd.CombinedOutput()

	assert.Error(t, err, "Command should fail")
	assert.Contains(t, string(output), "models/product.go")
	assert.Contains(t, string(output), "Product")
	assert.Contains(t, string(output), "created_at")
}

func createCompleteTestStructure(baseDir string) {
	migrationDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "db", "migrations", "go-migrate")
	os.MkdirAll(migrationDir, 0755)

	sqlContent := `CREATE TABLE IF NOT EXISTS products
(
    id  uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        text,
    description text,
    price       numeric,
    created_at  timestamp with time zone,
    updated_at  timestamp with time zone,
    deleted_at  timestamp with time zone
);`
	os.WriteFile(filepath.Join(migrationDir, "000002_create_products_table.up.sql"), []byte(sqlContent), 0644)

	modelsDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "models")
	os.MkdirAll(modelsDir, 0755)

	modelContent := `package models

import "time"

type Product struct {
	Id          string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}`
	os.WriteFile(filepath.Join(modelsDir, "product.go"), []byte(modelContent), 0644)

	dtosDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "dtos", "v1")
	os.MkdirAll(dtosDir, 0755)

	dtoContent := `package v1

import "time"

type ProductDto struct {
	Id          string ` + "`json:\"id\"`" + `
	Name        string ` + "`json:\"name\"`" + `
	Description string ` + "`json:\"description\"`" + `
	Price       float64 ` + "`json:\"price\"`" + `
	CreatedAt   time.Time ` + "`json:\"createdAt\"`" + `
	UpdatedAt   time.Time ` + "`json:\"updatedAt\"`" + `
}`
	os.WriteFile(filepath.Join(dtosDir, "product_dto.go"), []byte(dtoContent), 0644)

	datamodelsDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "data", "datamodels")
	os.MkdirAll(datamodelsDir, 0755)

	datamodelContent := `package datamodels

import "time"

type ProductDataModel struct {
	Id          string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}`
	os.WriteFile(filepath.Join(datamodelsDir, "product_data_model.go"), []byte(datamodelContent), 0644)

	eventsDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "features", "creatingproduct", "v1", "events", "integrationevents")
	os.MkdirAll(eventsDir, 0755)

	eventContent := `package integrationevents

import "time"

type ProductCreatedV1 struct {
	Id          string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}`
	os.WriteFile(filepath.Join(eventsDir, "product_created.go"), []byte(eventContent), 0644)

	updatedEventsDir := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "features", "updatingproduct", "v1", "events", "integrationevents")
	os.MkdirAll(updatedEventsDir, 0755)

	updatedEventContent := `package integrationevents

import "time"

type ProductUpdatedV1 struct {
	Id          string
	Name        string
	Description string
	Price       float64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}`
	os.WriteFile(filepath.Join(updatedEventsDir, "product_updated.go"), []byte(updatedEventContent), 0644)
}

func removeSQLField(baseDir string, fieldName string) {
	sqlFile := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "db", "migrations", "go-migrate", "000002_create_products_table.up.sql")
	content, _ := os.ReadFile(sqlFile)

	lines := strings.Split(string(content), "\n")
	var newLines []string
	for _, line := range lines {
		if !strings.Contains(line, fieldName) {
			newLines = append(newLines, line)
		}
	}

	os.WriteFile(sqlFile, []byte(strings.Join(newLines, "\n")), 0644)
}

func removeModelField(baseDir string, fieldName string) {
	modelFile := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "models", "product.go")
	content, _ := os.ReadFile(modelFile)

	lines := strings.Split(string(content), "\n")
	var newLines []string
	for _, line := range lines {
		if !strings.Contains(line, fieldName) {
			newLines = append(newLines, line)
		}
	}

	os.WriteFile(modelFile, []byte(strings.Join(newLines, "\n")), 0644)
}

func removeDtoField(baseDir string, fieldName string) {
	dtoFile := filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "dtos", "v1", "product_dto.go")
	content, _ := os.ReadFile(dtoFile)

	lines := strings.Split(string(content), "\n")
	var newLines []string
	for _, line := range lines {
		if !strings.Contains(line, fieldName) {
			newLines = append(newLines, line)
		}
	}

	os.WriteFile(dtoFile, []byte(strings.Join(newLines, "\n")), 0644)
}

func removeEventField(baseDir string, fieldName string) {
	eventFiles := []string{
		filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "features", "creatingproduct", "v1", "events", "integrationevents", "product_created.go"),
		filepath.Join(baseDir, "internal", "services", "catalogwriteservice", "internal", "products", "features", "updatingproduct", "v1", "events", "integrationevents", "product_updated.go"),
	}

	for _, eventFile := range eventFiles {
		content, _ := os.ReadFile(eventFile)

		lines := strings.Split(string(content), "\n")
		var newLines []string
		for _, line := range lines {
			if !strings.Contains(line, fieldName) {
				newLines = append(newLines, line)
			}
		}

		os.WriteFile(eventFile, []byte(strings.Join(newLines, "\n")), 0644)
	}
}

func createCheckerInTemp(baseDir string) {
	checkerDir := filepath.Join(baseDir, "internal", "pkg", "migration", "checker")
	os.MkdirAll(checkerDir, 0755)

	currentDir, _ := os.Getwd()
	sourceChecker := filepath.Join(currentDir, "main.go")
	content, _ := os.ReadFile(sourceChecker)
	os.WriteFile(filepath.Join(checkerDir, "main.go"), content, 0644)

	modContent := `module testchecker

go 1.22
`
	os.WriteFile(filepath.Join(checkerDir, "go.mod"), []byte(modContent), 0644)
}
