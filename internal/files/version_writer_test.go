package files_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx3stn/vrsn/internal/files"
)

func TestWriteVersionToFile(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		parentDir     string
		inputFile     string
		newVersion    string
		expectedError error
	}{
		"ReturnsErrorWhenBestEffortMatchingFindsNoVersion": {
			parentDir:     "all",
			inputFile:     "foo.txt",
			newVersion:    "",
			expectedError: files.ErrGettingVersionBestEffort,
		},
		"WritesVersionToSingleQuotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "version.ts",
			newVersion:    "0.0.11",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidBestEffortFile": {
			parentDir:     "no-version",
			inputFile:     "version.ts",
			newVersion:    "",
			expectedError: files.ErrGettingVersionBestEffort,
		},
		"WritesVersionToDoubleQuotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "version.js",
			newVersion:    "1.5.1",
			expectedError: nil,
		},
		"WritesVersionToUnquotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "app.conf",
			newVersion:    "0.3.3",
			expectedError: nil,
		},
		"WritesVersionToYAMLFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "app.yaml",
			newVersion:    "1.4.3",
			expectedError: nil,
		},
		"WritesVersionToChartYAML": {
			parentDir:     "all",
			inputFile:     "Chart.yaml",
			newVersion:    "0.1.1",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidChartYAML": {
			parentDir:     "no-version",
			inputFile:     "Chart.yaml",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromChartYAML,
		},
		"WritesVersionToBUILDBazel": {
			parentDir:     "all",
			inputFile:     "BUILD.bazel",
			newVersion:    "0.16.4",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidBUILDBazel": {
			parentDir:     "no-version",
			inputFile:     "BUILD.bazel",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromBuildBazel,
		},
		"WritesVersionToBazelModule": {
			parentDir:     "all",
			inputFile:     "MODULE.bazel",
			newVersion:    "0.0.24",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidBazelModule": {
			parentDir:     "no-version",
			inputFile:     "MODULE.bazel",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromBazelModule,
		},
		"WritesVersionToAndroidManifest": {
			parentDir:     "all",
			inputFile:     "AndroidManifest.xml",
			newVersion:    "2.14.742",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidAndroidManifest": {
			parentDir:     "no-version",
			inputFile:     "AndroidManifest.xml",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromAndroidManifest,
		},
		"WritesVersionToBuildGradle": {
			parentDir:     "all",
			inputFile:     "build.gradle",
			newVersion:    "1.3.0",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidBuildGradle": {
			parentDir:     "no-version",
			inputFile:     "build.gradle",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromBuildGradle,
		},
		"WritesVersionToBuildGradleKTS": {
			parentDir:     "all",
			inputFile:     "build.gradle.kts",
			newVersion:    "0.9.12",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidBuildGradleKTS": {
			parentDir:     "no-version",
			inputFile:     "build.gradle.kts",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromBuildGradle,
		},
		"WritesVersionToCargoTOML": {
			parentDir:     "all",
			inputFile:     "Cargo.toml",
			newVersion:    "2.14.741",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidCargoTOML": {
			parentDir:     "no-version",
			inputFile:     "Cargo.toml",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromTOML,
		},
		"WritesVersionToCMakeLists": {
			parentDir:     "all",
			inputFile:     "CMakeLists.txt",
			newVersion:    "1.3.0",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidCMakeLists": {
			parentDir:     "no-version",
			inputFile:     "CMakeLists.txt",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromCMakeLists,
		},
		"WritesVersionToPackageJSON": {
			parentDir:     "all",
			inputFile:     "package.json",
			newVersion:    "1.0.4",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidPackageJSON": {
			parentDir:     "no-version",
			inputFile:     "package.json",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromPackageJSON,
		},
		"WritesVersionToPyProjectTOML": {
			parentDir:     "all",
			inputFile:     "pyproject.toml",
			newVersion:    "9.8.123456",
			expectedError: nil,
		},
		"ReturnsErrorForInvalidPyProjectTOML": {
			parentDir:     "no-version",
			inputFile:     "pyproject.toml",
			newVersion:    "",
			expectedError: files.ErrGettingVersionFromTOML,
		},
		"WritesVersionToVERSIONFile": {
			parentDir:     "all",
			inputFile:     "VERSION",
			newVersion:    "6.6.6",
			expectedError: nil,
		},
		"WritesPrefixedVersionToBUILDBazel": {
			parentDir:     "prefixed",
			inputFile:     "BUILD.bazel",
			newVersion:    "v0.16.4",
			expectedError: nil,
		},
		"WritesPrefixedVersionToBuildGradle": {
			parentDir:     "prefixed",
			inputFile:     "build.gradle",
			newVersion:    "v1.3.0",
			expectedError: nil,
		},
		"WritesPrefixedVersionToBuildGradleKTS": {
			parentDir:     "prefixed",
			inputFile:     "build.gradle.kts",
			newVersion:    "v0.9.12",
			expectedError: nil,
		},
		"WritesPrefixedVersionToCargoTOML": {
			parentDir:     "prefixed",
			inputFile:     "Cargo.toml",
			newVersion:    "v2.14.741",
			expectedError: nil,
		},
		"WritesPrefixedVersionToCMakeLists": {
			parentDir:     "prefixed",
			inputFile:     "CMakeLists.txt",
			newVersion:    "v1.3.0",
			expectedError: nil,
		},
		"WritesPrefixedVersionToPackageJSON": {
			parentDir:     "prefixed",
			inputFile:     "package.json",
			newVersion:    "v1.0.4",
			expectedError: nil,
		},
		"WritesPrefixedVersionToPyProjectTOML": {
			parentDir:     "prefixed",
			inputFile:     "pyproject.toml",
			newVersion:    "v9.8.123456",
			expectedError: nil,
		},
		"WritesPrefixedVersionToVERSIONFile": {
			parentDir:     "prefixed",
			inputFile:     "VERSION",
			newVersion:    "v6.6.6",
			expectedError: nil,
		},
		"WritesPrefixedVersionToBestEffortFile": {
			parentDir:     "prefixed",
			inputFile:     "version.ts",
			newVersion:    "v0.0.10",
			expectedError: nil,
		},
		"WritesPrefixedVersionToChartYAML": {
			parentDir:     "prefixed",
			inputFile:     "Chart.yaml",
			newVersion:    "v0.1.1",
			expectedError: nil,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tmpDir := copyTestFile(t, tc.parentDir, tc.inputFile)
			err := files.WriteVersionToFile(
				tmpDir,
				tc.inputFile,
				files.WriteOptions{NewVersion: tc.newVersion},
			)
			require.ErrorIs(t, err, tc.expectedError)

			if err != nil {
				return
			}

			actual, err := files.GetVersionFromFile(tmpDir, tc.inputFile)
			require.NoError(t, err)

			assert.Equal(t, tc.newVersion, actual)
		})
	}
}

// TestWriteVersionToFileOnlyUpdatesFirstMatch is the regression test for
// files where other version strings, such as dependency constraints, sit
// alongside the package version and must not be rewritten by a bump.
func TestWriteVersionToFileOnlyUpdatesFirstMatch(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		inputFile        string
		expectedContents string
	}{
		"OnlyUpdatesPackageVersionInCargoTOML": {
			inputFile: "Cargo.toml",
			expectedContents: `[package]
name = "with-deps"
version = "2.0.0"
authors = ["me"]
license = "GPL-3.0"

[dependencies]
tokio = { version = "1.38.2", features = ["full"] }
serde = { version = "1.0.219" }
`,
		},
		"OnlyUpdatesPackageVersionInPyProjectTOML": {
			inputFile: "pyproject.toml",
			expectedContents: `[tool.poetry]
name = "with-deps"
version = "2.0.0"
description = "testing dependency versions are not clobbered"

[tool.poetry.dependencies]
python = "3.11.4"
requests = { version = "2.32.3" }
`,
		},
		"OnlyUpdatesChartVersionInChartYAML": {
			inputFile: "Chart.yaml",
			expectedContents: `apiVersion: v2
name: with-deps
dependencies:
  - name: redis
    version: 17.0.0
    repository: https://charts.example.com
version: 2.0.0
appVersion: "1.0.0"
`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tmpDir := copyTestFile(t, "with-deps", tc.inputFile)
			err := files.WriteVersionToFile(
				tmpDir,
				tc.inputFile,
				files.WriteOptions{NewVersion: "2.0.0"},
			)
			require.NoError(t, err)

			actual, err := os.ReadFile(filepath.Clean(filepath.Join(tmpDir, tc.inputFile)))
			require.NoError(t, err)

			assert.Equal(t, tc.expectedContents, string(actual))
		})
	}
}

// TestWriteVersionToFileAndroidVersionCode checks android:versionCode is only
// bumped when a code is supplied, is left untouched otherwise, and that a
// missing versionCode attribute is a hard error when a bump was requested.
func TestWriteVersionToFileAndroidVersionCode(t *testing.T) {
	t.Parallel()

	const withCode = `<manifest
    android:versionCode="10203"
    android:versionName="1.2.3">
</manifest>
`

	const withoutCode = `<manifest
    android:versionName="1.2.3">
</manifest>
`

	testCases := map[string]struct {
		content          string
		opts             files.WriteOptions
		expectedError    error
		expectedContents string
	}{
		"BumpsVersionCodeWhenSupplied": {
			content: withCode,
			opts:    files.WriteOptions{NewVersion: "1.3.0", AndroidVersionCode: "10300"},
			expectedContents: `<manifest
    android:versionCode="10300"
    android:versionName="1.3.0">
</manifest>
`,
		},
		"LeavesVersionCodeWhenNotSupplied": {
			content: withCode,
			opts:    files.WriteOptions{NewVersion: "1.3.0"},
			expectedContents: `<manifest
    android:versionCode="10203"
    android:versionName="1.3.0">
</manifest>
`,
		},
		"ErrorsWhenVersionCodeMissing": {
			content:       withoutCode,
			opts:          files.WriteOptions{NewVersion: "1.3.0", AndroidVersionCode: "10300"},
			expectedError: files.ErrGettingVersionCodeFromAndroidManifest,
			// the file is left unchanged when the bump errors.
			expectedContents: withoutCode,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			file := "AndroidManifest.xml"
			require.NoError(
				t,
				os.WriteFile(filepath.Clean(filepath.Join(dir, file)), []byte(tc.content), 0o600),
			)

			err := files.WriteVersionToFile(dir, file, tc.opts)
			require.ErrorIs(t, err, tc.expectedError)

			actual, readErr := os.ReadFile(filepath.Clean(filepath.Join(dir, file)))
			require.NoError(t, readErr)
			assert.Equal(t, tc.expectedContents, string(actual))
		})
	}
}

// TestWriteVersionToFilePreservesPermissions checks the original file mode
// survives the temp file replacing the version file.
func TestWriteVersionToFilePreservesPermissions(t *testing.T) {
	t.Parallel()

	tmpDir := copyTestFile(t, "all", "VERSION")
	path := filepath.Join(tmpDir, "VERSION")
	// #nosec G302 -- a non default mode is the point of this test.
	require.NoError(t, os.Chmod(path, 0o644))

	err := files.WriteVersionToFile(tmpDir, "VERSION", files.WriteOptions{NewVersion: "1.2.3"})
	require.NoError(t, err)

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
}

// TestWriteVersionToFileWithAbsolutePath checks absolute file paths are used
// as is rather than being joined to the current directory.
func TestWriteVersionToFileWithAbsolutePath(t *testing.T) {
	t.Parallel()

	tmpDir := copyTestFile(t, "all", "VERSION")
	absPath := filepath.Join(tmpDir, "VERSION")

	err := files.WriteVersionToFile(
		"/some/other/dir",
		absPath,
		files.WriteOptions{NewVersion: "4.5.6"},
	)
	require.NoError(t, err)

	actual, err := files.GetVersionFromFile("/another/dir", absPath)
	require.NoError(t, err)
	assert.Equal(t, "4.5.6", actual)
}

func copyTestFile(t *testing.T, parentDir, filename string) string {
	t.Helper()

	tmpDir := t.TempDir()
	originalPath := filepath.Join("testdata", parentDir, filename)

	data, err := os.ReadFile(filepath.Clean(originalPath))
	require.NoError(t, err)

	testPath := filepath.Join(tmpDir, filename)
	//#nosec: G703
	err = os.WriteFile(testPath, data, 0o600)
	require.NoError(t, err)

	return tmpDir
}
