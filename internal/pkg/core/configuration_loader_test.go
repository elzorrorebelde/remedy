/*
 * Copyright 2018-2020 Florent Biville (@fbiville)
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

package core_test

import (
	"fmt"
	"github.com/elzorrorebelde/remedy/internal/pkg/core"
	"github.com/elzorrorebelde/remedy/internal/pkg/fs_mocks"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
	json "github.com/xeipuuv/gojsonschema"
)

var _ = Describe("Configuration loader", func() {
	var (
		t          GinkgoTInterface
		fileReader *fs_mocks.FileReader
		loader     core.ConfigurationFileLoader

		configurationUri string
	)

	BeforeEach(func() {
		t = GinkgoT()
		fileReader = new(fs_mocks.FileReader)
		loader = core.ConfigurationFileLoader{
			Reader:         fileReader,
			SchemaLocation: "file://../../../docs/schema.json",
			SchemaLoader:   &LocalSchemaLoader{},
		}
		configurationUri = fmt.Sprintf("file://%s", "remedy.json")
	})

	AfterEach(func() {
		fileReader.AssertExpectations(t)
	})

	It("accepts and loads minimal valid configuration", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "slashstar", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "slashstar",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("accepts and loads valid configuration with // comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "slashslash", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}], "data": []}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "slashslash",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path:         &configurationUri,
			TemplateData: []core.OwnerData{},
		}))
	})

	It("migrates the legacy data object into owner entries", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "slashslash", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}], "data": {"Owner": "John Doe"}}`), nil)

		configuration, validationError := loader.LoadFile(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration.TemplateData).To(Equal([]core.OwnerData{{Owner: "John Doe"}}))
	})

	It("accepts and loads valid configuration with -- comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "dashdash", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "dashdash",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("accepts and loads valid configuration with ; comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "semicolon", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "semicolon",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("accepts and loads valid configuration with # comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "hash", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "hash",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("accepts and loads valid configuration with REM comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "rem", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "rem",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("accepts and loads valid configuration with /** comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "slashstarstar", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "slashstarstar",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("accepts and loads comment style names in a case-insensitive way", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-file.txt", "style": "slAshStarStaR", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		configuration, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(BeNil())
		Expect(configuration).To(Equal(&core.Configuration{
			HeaderFile:   "some-file.txt",
			CommentStyle: "slashstarstar",
			Includes:     []string{"**/*.go"},
			Owners: []core.Owner{{
				Identifier: "John Doe",
				Emails:     []string{"john@example.com"},
				Since:      "123abcd",
			}},
			Path: &configurationUri,
		}))
	})

	It("rejects configuration with missing header file", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"style": "SlashStar", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).
			To(HaveSuffix("error with field 'headerFile': String length must be greater than or equal to 1"))
	})

	It("rejects configuration with missing comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).
			To(HavePrefix("error with field 'style': style must be one of the following:"))
	})

	It("rejects configuration with invalid comment style", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "invalid", includes": ["**/*.go"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError).To(MatchError("invalid character 'i' looking for beginning of object key string"))
	})

	It("rejects configuration with empty includes", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "SlashStar", "includes": [], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).To(Equal("error with field 'includes': Array must have at least 1 items"))
	})

	It("rejects configuration with empty includes", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "SlashSlash", "includes": [], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).To(HaveSuffix("Array must have at least 1 items"))
	})

	It("rejects configuration with missing owners", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "SlashSlash", "includes": ["*.go"]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).To(Equal("error with field 'owners': Invalid type. Expected: array, given: null"))
	})

	It("rejects configuration with empty owners", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "SlashSlash", "includes": ["*.go"], "owners": []}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).To(Equal("error with field 'owners': Array must have at least 1 items"))
	})

	It("rejects configuration that sets data, which remedy fills in", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "slashslash", "includes": ["**/*.*"], "owners": [{"identifier": "John Doe", "emails": ["john@example.com"], "since": "123abcd"}], "data": [{"owner": "John Doe", "yearStart": "2019", "yearEnd": "2022"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).To(ContainSubstring("data.0."))
		Expect(validationError.Error()).To(ContainSubstring("Must not validate the schema (not)"))
	})

	It("rejects configuration with an owner email that is not an email", func() {
		fileReader.On("Read", configurationUri).
			Return([]byte(`{"headerFile": "some-header.txt", "style": "slashslash", "includes": ["**/*.*"], "owners": [{"identifier": "John Doe", "emails": [], "since": "123abcd"}]}`), nil)

		_, validationError := loader.ValidateAndLoad(configurationUri)

		Expect(validationError.Error()).To(Equal("error with field 'owners.0.emails': Array must have at least 1 items"))
	})

})

// LocalSchemaLoader loads the JSON schema from a local file.
type LocalSchemaLoader struct{}

// Load loads the JSON schema at schemaLocation and panics when it cannot be
// parsed.
func (*LocalSchemaLoader) Load(schemaLocation string) *json.Schema {
	schema, err := json.NewSchema(json.NewReferenceLoader(schemaLocation))
	if err != nil {
		panic(err)
	}
	return schema
}
