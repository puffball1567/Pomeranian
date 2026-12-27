package nativebuild

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	packageName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	cmakeName   = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.+-]*$`)
)

type cmakeTarget struct{ Package, Target string }

func parseTargets(values []string) ([]cmakeTarget, error) {
	targets := make([]cmakeTarget, 0, len(values))
	for _, value := range values {
		name, target, ok := strings.Cut(value, "=")
		namespace, symbol, qualified := strings.Cut(target, "::")
		if !ok || !qualified || !cmakeName.MatchString(name) || !cmakeName.MatchString(namespace) || !cmakeName.MatchString(symbol) {
			return nil, fmt.Errorf("invalid CMake dependency %q; expected PACKAGE=PACKAGE::TARGET", value)
		}
		targets = append(targets, cmakeTarget{name, target})
	}
	return targets, nil
}

func (tools *PackageTools) configureOptions(cxx string) ([]string, error) {
	for _, tool := range []*string{&tools.CMake, &tools.Ninja} {
		resolved, err := exec.LookPath(*tool)
		if err != nil {
			return nil, fmt.Errorf("library packaging tool: %w", err)
		}
		*tool, err = filepath.Abs(resolved)
		if err != nil {
			return nil, err
		}
	}
	args := []string{"-G", "Ninja", "-DCMAKE_CXX_COMPILER:FILEPATH=" + cxx, "-DCMAKE_MAKE_PROGRAM:FILEPATH=" + tools.Ninja,
		"-DCMAKE_EXPORT_COMPILE_COMMANDS=ON", "-DCMAKE_CXX_FLAGS:STRING=", "-DCMAKE_BUILD_TYPE:STRING="}
	if tools.Manifest == "" {
		if tools.VcpkgRoot != "" {
			return nil, fmt.Errorf("-vcpkg-root requires -vcpkg-manifest")
		}
		return args, nil
	}
	manifest, err := filepath.Abs(tools.Manifest)
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(manifest); err != nil || !info.Mode().IsRegular() || filepath.Base(manifest) != "vcpkg.json" {
		return nil, fmt.Errorf("vcpkg manifest must be an existing vcpkg.json file")
	}
	if tools.VcpkgRoot == "" {
		tools.VcpkgRoot = os.Getenv("VCPKG_ROOT")
	}
	if tools.VcpkgRoot == "" {
		return nil, fmt.Errorf("select vcpkg with -vcpkg-root or VCPKG_ROOT")
	}
	toolchain, err := filepath.Abs(filepath.Join(tools.VcpkgRoot, "scripts", "buildsystems", "vcpkg.cmake"))
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(toolchain); err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("vcpkg toolchain file unavailable: %s", toolchain)
	}
	return append(args, "-DCMAKE_TOOLCHAIN_FILE:FILEPATH="+toolchain,
		"-DVCPKG_MANIFEST_DIR:PATH="+filepath.Dir(manifest), "-DVCPKG_TARGET_TRIPLET=x64-linux"), nil
}

func writeCMakePackage(dir string, o Options, threads bool, targets []cmakeTarget, headers sourcecompiler.LibraryHeaders, shared bool) error {
	name := o.Source.Library
	var project, config strings.Builder
	kind, scope := "STATIC", "PUBLIC"
	if shared {
		kind, scope = "SHARED", "PRIVATE"
	}
	fmt.Fprintf(&project, `cmake_minimum_required(VERSION 3.16)
project(pomeranian_package LANGUAGES CXX)
if(NOT CMAKE_CXX_COMPILER_ID STREQUAL "Clang")
  message(FATAL_ERROR "Pomeranian library packages require Clang")
endif()
add_library(pome_archive %s library.cpp)
set_target_properties(pome_archive PROPERTIES OUTPUT_NAME %s EXPORT_NAME %s
  CXX_STANDARD 20 CXX_STANDARD_REQUIRED ON CXX_EXTENSIONS OFF POSITION_INDEPENDENT_CODE ON)
target_compile_features(pome_archive %s cxx_std_20)
target_compile_options(pome_archive PRIVATE -O%d -Wall -Wextra -Werror)
target_include_directories(pome_archive PUBLIC "$<INSTALL_INTERFACE:include>")
`, kind, name, name, scope, o.Optimize)
	if o.Source.DebugLocations {
		fmt.Fprintln(&project, "target_compile_options(pome_archive PRIVATE -g -gdwarf-4)")
	}
	if shared {
		if err := writeExportMap(dir, headers.CSymbols); err != nil {
			return err
		}
		fmt.Fprintln(&project, `target_link_options(pome_archive PRIVATE "LINKER:-z,defs" "LINKER:--version-script=${CMAKE_CURRENT_SOURCE_DIR}/exports.map")`)
	}
	for _, path := range o.IncludeDirs {
		if strings.ContainsAny(path, "\r\n;") || strings.Contains(path, "$<") {
			return fmt.Errorf("unsupported CMake include path: %s", path)
		}
		fmt.Fprintf(&project, "target_include_directories(pome_archive PRIVATE %s)\n", cmakeLiteral(path))
	}
	for _, define := range o.Source.CPPDefines {
		fmt.Fprintf(&project, "target_compile_definitions(pome_archive %s %s)\n", scope, cmakeLiteral(define))
	}
	config.WriteString("include(CMakeFindDependencyMacro)\n")
	if threads {
		targets = append(targets, cmakeTarget{"Threads", "Threads::Threads"})
		fmt.Fprintln(&project, "target_compile_options(pome_archive PRIVATE -pthread)")
	}
	for _, dependency := range targets {
		fmt.Fprintf(&project, "find_package(%s REQUIRED)\ntarget_link_libraries(pome_archive %s %s)\n", dependency.Package, scope, dependency.Target)
		if !shared {
			fmt.Fprintf(&config, "find_dependency(%s)\n", dependency.Package)
		}
	}
	fmt.Fprintf(&config, "include(\"${CMAKE_CURRENT_LIST_DIR}/%sTargets.cmake\")\n", name)
	fmt.Fprintf(&project, `install(TARGETS pome_archive EXPORT pome_targets ARCHIVE DESTINATION lib LIBRARY DESTINATION lib)
install(EXPORT pome_targets FILE %sTargets.cmake NAMESPACE %s:: DESTINATION lib/cmake/%s)
install(FILES %sConfig.cmake DESTINATION lib/cmake/%s)
`, name, name, name, name, name)
	for ext, body := range packageHeaders(headers, shared) {
		if err := os.WriteFile(filepath.Join(dir, name+ext), body, 0644); err != nil {
			return err
		}
		fmt.Fprintf(&project, "install(FILES %s DESTINATION include)\n", name+ext)
	}
	for _, file := range []struct {
		name string
		data []byte
	}{{"CMakeLists.txt", []byte(project.String())}, {name + "Config.cmake", []byte(config.String())}} {
		if err := os.WriteFile(filepath.Join(dir, file.name), file.data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func cmakeLiteral(value string) string {
	delimiter := ""
	for strings.Contains(value, "]"+delimiter+"]") {
		delimiter += "="
	}
	return "[" + delimiter + "[" + value + "]" + delimiter + "]"
}
