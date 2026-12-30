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

package main

import (
	"flag"
	"github.com/elzorrorebelde/remedy/internal/pkg/core"
	"github.com/elzorrorebelde/remedy/internal/pkg/fs"
	"log"
)

// main wires the default dependencies together, loads the configuration, runs
// remedy and tracks the execution.
func main() {
	log.Print("Starting...")

	configFile := flag.String("configuration", "remedy.json", "Path to configuration file")
	trackerName := flag.String("tracker", ".remedy-run", "Name of the execution tracker file, created at the repository root")
	flag.Parse()
	if err := core.ValidateTrackerName(*trackerName); err != nil {
		log.Fatalf("remedy configuration error\n\t%v\n", err)
	}

	// dependency graph - begin
	environment := core.DefaultEnvironment()
	fileSystem := environment.FileSystem
	configLoader := &core.ConfigurationFileLoader{
		Reader:         fileSystem.FileReader,
		SchemaLocation: environment.SchemaLocation,
		SchemaLoader:   &core.JsonSchemaFileLoader{},
	}
	executionTracker := &core.ExecutionVcsTracker{
		Versioning:      environment.VersioningClient.GetClient(),
		FileSystem:      fileSystem,
		Clock:           environment.Clock,
		ConfigLoader:    configLoader,
		TrackerFileName: *trackerName,
	}
	configurationResolver := &core.ConfigurationResolver{
		Environment:      environment,
		ExecutionTracker: executionTracker,
		PathMatcher:      &fs.ZglobPathMatcher{},
	}
	remedy := &core.Remedy{Fs: fileSystem, Clock: environment.Clock}
	// dependency graph - end

	configFile, configuration := loadConfiguration(configFile, configLoader, configurationResolver)
	if len(configuration.Files) > 0 {
		remedy.Run(configuration)
		if err := executionTracker.TrackExecution(configFile); err != nil {
			log.Printf("remedy warning, could not save current execution, see below for details\n\t%v\n", err)
		}
	} else {
		log.Print("No files to process")
	}

	log.Print("Done!")
}

// loadConfiguration validates and loads the configuration file and resolves
// the change set to apply.
func loadConfiguration(configFile *string, configLoader *core.ConfigurationFileLoader, configResolver *core.ConfigurationResolver) (*string, *core.ChangeSet) {
	userConfiguration, err := configLoader.ValidateAndLoad(*configFile)
	if err != nil {
		log.Fatalf("remedy configuration error, cannot load\n\t%v\n", err)
	}
	configuration, err := configResolver.ResolveEagerly(userConfiguration)
	if err != nil {
		log.Fatalf("remedy configuration error, cannot parse\n\t%v\n", err)
	}
	return configFile, configuration
}
