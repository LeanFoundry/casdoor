// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LeanFoundry/door/conf"
	"github.com/LeanFoundry/door/util"
	"github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus"
	io_prometheus_client "github.com/prometheus/client_model/go"
)

// Door was called Casdoor before. An existing install keeps its data under the old names, which are used
// when the new ones don't exist yet.
const (
	databaseName       = "door"
	legacyDatabaseName = "casdoor"

	legacyVerificationCodeGrantType = "urn:casdoor:params:oauth:grant-type:verification-code"
)

var reDatabaseName = regexp.MustCompile(`(^| )dbname=` + databaseName + `( |$)`)

// resolveLegacyDatabase returns the data source and database name to use: the ones given, or the old
// database when the data source has the new default name, no such database exists and the old one does
func resolveLegacyDatabase(driverName string, dataSourceName string, dbName string) (string, string, error) {
	switch driverName {
	case "sqlite", "sqlite3":
		file, query, hasQuery := strings.Cut(dataSourceName, "?")
		path := strings.TrimPrefix(file, "file:")
		legacyPath := filepath.Join(filepath.Dir(path), legacyDatabaseName+".db")
		if filepath.Base(path) != databaseName+".db" || util.FileExist(path) || !util.FileExist(legacyPath) {
			return dataSourceName, dbName, nil
		}
		fmt.Printf("Using the existing database %s\n", legacyPath)
		file = strings.TrimSuffix(file, databaseName+".db") + legacyDatabaseName + ".db"
		if hasQuery {
			file += "?" + query
		}
		return file, dbName, nil
	case "postgres":
		if !reDatabaseName.MatchString(dataSourceName) {
			return dataSourceName, dbName, nil
		}
		exists, err := postgresDatabaseExists(dataSourceName)
		if err != nil || exists {
			return dataSourceName, dbName, err
		}
		legacyDataSourceName := reDatabaseName.ReplaceAllString(dataSourceName, "${1}dbname="+legacyDatabaseName+"${2}")
		exists, err = postgresDatabaseExists(legacyDataSourceName)
		if err != nil || !exists {
			return dataSourceName, dbName, err
		}
		fmt.Printf("Using the existing database %s\n", legacyDatabaseName)
		return legacyDataSourceName, legacyDatabaseName, nil
	default:
		return dataSourceName, dbName, nil
	}
}

// useExistingSqliteFile keeps an install made with SQLite on its file, after its deployment files moved on to pqlite
func useExistingSqliteFile(driverName string, dataSourceName string) (string, string) {
	file := conf.GetConfigString("existingSqliteFile")
	if file == "" || !util.FileExist(file) {
		return driverName, dataSourceName
	}
	fmt.Printf("Using the existing database %s\n", file)
	return "sqlite", "file:" + file + "?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
}

func postgresDatabaseExists(dataSourceName string) (bool, error) {
	db, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		return false, err
	}
	defer db.Close()

	err = db.Ping()
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code.Name() == "invalid_catalog_name" {
		return false, nil
	}
	return err == nil, err
}

func normalizeGrantType(grantType string) string {
	if grantType == legacyVerificationCodeGrantType {
		return VerificationCodeGrantType
	}
	return grantType
}

// AfterLoad is called by xorm for every application read from the database
func (application *Application) AfterLoad() {
	for i, grantType := range application.GrantTypes {
		application.GrantTypes[i] = normalizeGrantType(grantType)
	}
}

// MetricsGatherer also exports the metrics under their old names, which existing dashboards and alerts use
var MetricsGatherer = prometheus.GathererFunc(func() ([]*io_prometheus_client.MetricFamily, error) {
	families, err := prometheus.DefaultGatherer.Gather()
	for _, family := range families {
		if name, ok := strings.CutPrefix(family.GetName(), "door_"); ok {
			name = "casdoor_" + name
			families = append(families, &io_prometheus_client.MetricFamily{
				Name: &name, Help: family.Help, Type: family.Type, Unit: family.Unit, Metric: family.Metric,
			})
		}
	}
	return families, err
})
