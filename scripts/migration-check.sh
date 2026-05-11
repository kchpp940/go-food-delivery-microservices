#!/bin/bash

set -e

echo "Checking migration file naming conventions..."

HAS_ERROR=false

check_go_migrate_files() {
    local dir="$1"
    
    if [ ! -d "$dir" ]; then
        return
    fi
    
    echo "Checking go-migrate files in: $dir"
    
    local expectedUp
    local expectedDown
    local version
    
    for upFile in "$dir"/*.[0-9][0-9][0-9][0-9][0-9][0-9]*.up.sql; do
        [ -e "$upFile" ] || continue
        
        if [[ "$upFile" =~ ^.*/([0-9]{6})_([a-z0-9_]+)\.up\.sql$ ]]; then
            version="${BASH_REMATCH[1]}"
            name="${BASH_REMATCH[2]}"
            expectedDown="${dir}/${version}_${name}.down.sql"
            
            if [ ! -f "$expectedDown" ]; then
                echo "ERROR: Missing .down.sql file for: $upFile"
                echo "Expected: $expectedDown"
                HAS_ERROR=true
            fi
        else
            echo "ERROR: Invalid go-migrate up file naming: $upFile"
            echo "Expected format: VVVVVV_name.up.sql (6-digit version, lowercase with underscores)"
            HAS_ERROR=true
        fi
    done
    
    for downFile in "$dir"/*.[0-9][0-9][0-9][0-9][0-9][0-9]*.down.sql; do
        [ -e "$downFile" ] || continue
        
        if [[ "$downFile" =~ ^.*/([0-9]{6})_([a-z0-9_]+)\.down\.sql$ ]]; then
            version="${BASH_REMATCH[1]}"
            name="${BASH_REMATCH[2]}"
            expectedUp="${dir}/${version}_${name}.up.sql"
            
            if [ ! -f "$expectedUp" ]; then
                echo "ERROR: Missing .up.sql file for: $downFile"
                echo "Expected: $expectedUp"
                HAS_ERROR=true
            fi
        else
            echo "ERROR: Invalid go-migrate down file naming: $downFile"
            echo "Expected format: VVVVVV_name.down.sql (6-digit version, lowercase with underscores)"
            HAS_ERROR=true
        fi
    done
}

check_goose_files() {
    local dir="$1"
    
    if [ ! -d "$dir" ]; then
        return
    fi
    
    echo "Checking goose files in: $dir"
    
    for file in "$dir"/*.sql; do
        [ -e "$file" ] || continue
        
        if [[ "$file" =~ ^.*/([0-9]{5})_([a-z0-9_]+)\.sql$ ]]; then
            continue
        elif [[ "$file" =~ ^.*/[0-9]{14}_[a-z0-9_]+\.sql$ ]]; then
            continue
        else
            echo "ERROR: Invalid goose file naming: $file"
            echo "Expected format: VVVVV_name.sql (5-digit version, lowercase with underscores)"
            echo "Or timestamp format: YYYYMMDDHHMMSS_name.sql"
            HAS_ERROR=true
        fi
    done
}

check_atlas_files() {
    local dir="$1"
    
    if [ ! -d "$dir" ]; then
        return
    fi
    
    echo "Checking atlas files in: $dir"
    
    for file in "$dir"/*.sql; do
        [ -e "$file" ] || continue
        
        if [[ "$file" =~ ^.*/[0-9]{14}\.sql$ ]]; then
            continue
        elif [[ "$file" =~ ^.*/([0-9]{5})_([a-z0-9_]+)\.sql$ ]]; then
            continue
        else
            echo "ERROR: Invalid atlas migration file naming: $file"
            echo "Expected format: YYYYMMDDHHMMSS.sql (14-digit timestamp)"
            echo "Or: VVVVV_name.sql (5-digit version, lowercase with underscores)"
            HAS_ERROR=true
        fi
    done
}

services=("catalogwriteservice" "catalogreadservice" "orderservice")

for service in "${services[@]}"; do
    baseDir="./internal/services/$service/db/migrations"
    
    if [ -d "$baseDir" ]; then
        echo ""
        echo "================================================"
        echo "Checking migrations for service: $service"
        echo "================================================"
        
        check_go_migrate_files "$baseDir/go-migrate"
        check_goose_files "$baseDir/goose-migrate"
        check_atlas_files "$baseDir/atlas"
        check_goose_files "$baseDir/atlas/goose"
    fi
done

if [ "$HAS_ERROR" = true ]; then
    echo ""
    echo "================================================"
    echo "MIGRATION NAMING CHECK FAILED!"
    echo "Please fix the migration file naming issues above."
    echo "================================================"
    exit 1
fi

echo ""
echo "All migration file naming checks passed."
