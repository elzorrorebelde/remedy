/*
 * Copyright 2019 Florent Biville (@fbiville)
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
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	json_schema "github.com/xeipuuv/gojsonschema"
)

// ConfigurationLoader loads remedy configurations.
type ConfigurationLoader interface {
	// ValidateAndLoad reads the configuration file, validates it against the
	// JSON schema when one is available and normalizes the comment style name.
	ValidateAndLoad(path string) (*Configuration, error)
	// LoadFile reads and decodes the configuration file at path.
	LoadFile(path string) (*Configuration, error)
	// LoadBytes decodes a JSON configuration payload.
	LoadBytes(bytes []byte) (*Configuration, error)
}

type ConfigurationFileLoader struct {
	Reader         fs.FileReader
	SchemaLocation string
	SchemaLoader   JsonSchemaLoader
}

// ValidateAndLoad reads the configuration file, validates it against the JSON
// schema when one is available and normalizes the comment style name.
func (loader *ConfigurationFileLoader) ValidateAndLoad(path string) (*Configuration, error) {
	schema := loader.SchemaLoader.Load(loader.SchemaLocation)
	configuration, err := loader.LoadFile(path)
	if err != nil {
		return nil, err
	}
	if schema == nil {
		return configuration, nil
	}
	// normalize comment style names
	configuration.CommentStyle = strings.ToLower(configuration.CommentStyle)
	configurationPayload, err := json.Marshal(configuration)
	if err != nil {
		return nil, err
	}
	result, err := schema.Validate(json_schema.NewBytesLoader(configurationPayload))
	if err != nil {
		return nil, err
	}
	errs := result.Errors()
	if len(errs) > 0 {
		return nil, report(errs)
	}
	configuration.Path = &path
	return configuration, nil
}

// LoadFile reads and decodes the configuration file at path.
func (loader *ConfigurationFileLoader) LoadFile(path string) (*Configuration, error) {
	configurationPayload, err := loader.Reader.Read(path)
	if err != nil {
		return nil, err
	}
	return loader.LoadBytes(configurationPayload)
}

// LoadBytes decodes a JSON configuration payload.
func (loader *ConfigurationFileLoader) LoadBytes(configurationPayload []byte) (*Configuration, error) {
	result := Configuration{}
	err := json.Unmarshal(configurationPayload, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// report joins the schema validation errors into a single error.
func report(errs []json_schema.ResultError) error {
	var err error
	for _, validationError := range errs {
		details := validationError.Details()
		field := details["field"]
		err = errors.Join(fmt.Errorf("error with field '%s': %s", field, description(field, validationError)))
	}

	return err
}

// description explains a validation error, calling out the reserved data
// parameters by name.
func description(field interface{}, validationError json_schema.ResultError) string {
	for _, name := range []string{"Year", "YearRange", "StartYear", "EndYear"} {
		if field == fmt.Sprintf("data.%s", name) {
			return fmt.Sprintf("%s is a reserved data parameter and cannot be used", name)
		}
	}
	return validationError.Description()
}
