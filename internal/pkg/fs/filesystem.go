/*
 * Copyright 2018-2019 Florent Biville (@fbiville)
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

package fs

import (
	"log"
	"net/http"
	"os"
	"time"
)

type FileSystem struct {
	FileWriter FileWriter
	FileReader FileReader
}

// DefaultFileSystem returns an OS-backed filesystem.
func DefaultFileSystem() *FileSystem {
	return &FileSystem{
		FileWriter: &OsFileWriter{},
		FileReader: &OsFileReader{},
	}
}

// IsFile reports whether path exists and is a regular file.
func (fi *FileSystem) IsFile(path string) bool {
	info, err := fi.FileReader.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular()
}

// FileWriter opens and writes files.
type FileWriter interface {
	// Open opens path with the given flags and permissions.
	Open(path string, mask int, permissions os.FileMode) (File, error)
	// Write creates or truncates path with the given contents and permissions.
	Write(path string, contents string, permissions os.FileMode) error
}

type OsFileWriter struct{}

// Open opens path with the given flags and permissions.
func (*OsFileWriter) Open(name string, mask int, permissions os.FileMode) (File, error) {
	file, err := os.OpenFile(name, mask, permissions)
	return &OsFile{
		File: file,
	}, err
}

// Write creates or truncates path with the given contents and permissions.
func (*OsFileWriter) Write(path string, contents string, permissions os.FileMode) error {
	return os.WriteFile(path, []byte(contents), permissions)
}

// File is an open file.
type File interface {
	// Write writes the given bytes to the file.
	Write([]byte) error
	// Close closes the file.
	Close() error
}

type OsFile struct {
	File *os.File
}

// Write writes contents to the underlying file.
func (of *OsFile) Write(contents []byte) error {
	_, err := of.File.Write(contents)
	return err
}

// Close closes the underlying file.
func (of *OsFile) Close() error {
	return of.File.Close()
}

// FileReader reads files and their metadata.
type FileReader interface {
	http.FileSystem
	// Read returns the contents of path.
	Read(path string) ([]byte, error)
	// Stat returns the file information of path.
	Stat(path string) (os.FileInfo, error)
}

type OsFileReader struct{}

// Read returns the contents of path.
func (*OsFileReader) Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Stat returns the file information of path.
func (*OsFileReader) Stat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// Open opens path as an http.File.
func (*OsFileReader) Open(name string) (http.File, error) {
	return os.Open(name)
}

// UnsafeClose closes the file and exits the program when it fails.
func UnsafeClose(file File) {
	err := file.Close()
	if err != nil {
		log.Fatalf("remedy execution error, cannot close file %v\n\t%v", file, err)
	}
}

// FakeFileInfo is a test implementation of os.FileInfo exposing only the file
// mode.
type FakeFileInfo struct {
	FileMode os.FileMode
}

// Name always panics: it is not implemented.
func (*FakeFileInfo) Name() string { panic("not implemented") }

// Size always panics: it is not implemented.
func (*FakeFileInfo) Size() int64 { panic("not implemented") }

// ModTime always panics: it is not implemented.
func (*FakeFileInfo) ModTime() time.Time { panic("not implemented") }

// IsDir always panics: it is not implemented.
func (*FakeFileInfo) IsDir() bool { panic("not implemented") }

// Sys always panics: it is not implemented.
func (*FakeFileInfo) Sys() interface{} { panic("not implemented") }

// Mode returns the file mode this fake was built with.
func (ffi *FakeFileInfo) Mode() os.FileMode {
	return ffi.FileMode
}
