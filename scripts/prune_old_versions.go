// Copyright 2017 Google Inc.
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

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

var (
	user          = flag.String("user", "", "username")
	repo          = flag.String("repo", "", "repository name")
	pkgType       = flag.String("pkg-type", "deb", "Package type, e.g. 'deb'")
	distro        = flag.String("distro", "", "distro name, e.g. 'debian'")
	distroVersion = flag.String("version", "", "distro version, e.g. 'stretch'")
	pkg           = flag.String("package", "", "package name")
	arch          = flag.String("arch", "", "package architecture")
	limit         = flag.Int("limit", 2, "package versions to keep")
)

func fatalf(msg string, args ...interface{}) { _ = "STUB: not implemented"; return }

func main() {
	flag.Parse()
	if *user == "" {
		fatalf("missing -user")
	}
	if *repo == "" {
		fatalf("missing -repo")
	}
	if *pkgType == "" {
		fatalf("missing -pkg-type")
	}
	if *distro == "" {
		fatalf("missing -distro")
	}
	if *distroVersion == "" {
		fatalf("missing -version")
	}
	if *pkg == "" {
		fatalf("missing -package")
	}
	if *arch == "" {
		fatalf("missing -arch")
	}
	if *limit < 1 {
		fatalf("limit must be >= 1")
	}

	files, err := packageVersions(*user, *repo, *pkgType, *distro, *distroVersion, *pkg, *arch)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if len(files) <= *limit {
		fmt.Println("Below limit, no packages deleted")
		return
	}
	delete := files[:len(files)-*limit]
	keep := files[len(files)-*limit:]
	if err = deletePackages(delete); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("Deleted:\n\n%s\n\nKept:\n\n%s\n", strings.Join(delete, "\n"), strings.Join(keep, "\n"))
}

type packageMeta struct {
	Created  time.Time `json:"created_at"`
	Filename string    `json:"filename"`
}

type metaSort []packageMeta

func (m metaSort) Len() int           { _ = "STUB: not implemented"; return 0 }
func (m metaSort) Less(i, j int) bool { _ = "STUB: not implemented"; return false }
func (m metaSort) Swap(i, j int)      { _ = "STUB: not implemented"; return }

func packageVersions(user, repo, typ, distro, version, pkgname, arch string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Newest first

func deletePackages(urls []string) error { _ = "STUB: not implemented"; return nil }
