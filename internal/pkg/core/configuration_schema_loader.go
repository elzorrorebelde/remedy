/*
 * Copyright 2020 Florent Biville (@fbiville)
 * Copyright 2026 Jorge Javier Araya Navarro
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package core

import (
	json_schema "github.com/xeipuuv/gojsonschema"
	"log"
)

type JsonSchemaLoader interface {
	// loads specified JSON schema or nil if an error occurs
	Load(schemaLocation string) *json_schema.Schema
}

type JsonSchemaFileLoader struct{}

// Load downloads and parses the JSON schema. It returns nil when the schema
// cannot be loaded, so that configuration validation is skipped.
func (*JsonSchemaFileLoader) Load(schemaLocation string) *json_schema.Schema {
	schema, err := json_schema.NewSchema(json_schema.NewReferenceLoader(schemaLocation))
	if err != nil {
		log.Printf("remedy configuration warning: cannot load schema, skipping configuration validation. See reason below:\n\t%v\n", err)
		return nil
	}
	return schema
}
