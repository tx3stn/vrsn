package files_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx3stn/vrsn/internal/files"
)

func TestGetVersionFromFile(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		parentDir     string
		inputFile     string
		expectedError error
		expected      string
	}{
		"ReturnsErrorWhenBestEffortMatchingFindsNoVersion": {
			parentDir:     "all",
			inputFile:     "foo.txt",
			expectedError: files.ErrGettingVersionBestEffort,
			expected:      "",
		},
		"ReturnsVersionFromAndroidManifest": {
			parentDir:     "all",
			inputFile:     "AndroidManifest.xml",
			expectedError: nil,
			expected:      "2.14.741",
		},
		"ReturnsErrorFromInvalidAndroidManifest": {
			parentDir:     "no-version",
			inputFile:     "AndroidManifest.xml",
			expectedError: files.ErrGettingVersionFromAndroidManifest,
			expected:      "",
		},
		"ReturnsVersionFromSingleQuotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "version.ts",
			expectedError: nil,
			expected:      "0.0.10",
		},
		"ReturnsErrorFromInvalidBestEffortFile": {
			parentDir:     "no-version",
			inputFile:     "version.ts",
			expectedError: files.ErrGettingVersionBestEffort,
			expected:      "",
		},
		"ReturnsVersionFromDoubleQuotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "version.js",
			expectedError: nil,
			expected:      "1.5.0",
		},
		"ReturnsVersionFromUnquotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "app.conf",
			expectedError: nil,
			expected:      "0.3.2",
		},
		"ReturnsVersionFromYAMLFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "app.yaml",
			expectedError: nil,
			expected:      "1.4.2",
		},
		"ReturnsVersionFromChartYAML": {
			parentDir:     "all",
			inputFile:     "Chart.yaml",
			expectedError: nil,
			expected:      "0.1.0",
		},
		"ReturnsTopLevelVersionFromChartYAMLWithDependencies": {
			parentDir:     "with-deps",
			inputFile:     "Chart.yaml",
			expectedError: nil,
			expected:      "1.0.0",
		},
		"ReturnsErrorFromInvalidChartYAML": {
			parentDir:     "no-version",
			inputFile:     "Chart.yaml",
			expectedError: files.ErrGettingVersionFromChartYAML,
			expected:      "",
		},
		"ReturnsVersionFromBUILDBazel": {
			parentDir:     "all",
			inputFile:     "BUILD.bazel",
			expectedError: nil,
			expected:      "0.16.4",
		},
		"ReturnsErrorFromInvalidBUILDBazel": {
			parentDir:     "no-version",
			inputFile:     "BUILD.bazel",
			expectedError: files.ErrGettingVersionFromBuildBazel,
			expected:      "",
		},
		"ReturnsErrorFromInvalidBazelModule": {
			parentDir:     "no-version",
			inputFile:     "MODULE.bazel",
			expectedError: files.ErrGettingVersionFromBazelModule,
			expected:      "",
		},
		"ReturnsVersionFromBuildGradle": {
			parentDir:     "all",
			inputFile:     "build.gradle",
			expectedError: nil,
			expected:      "1.3.0",
		},
		"ReturnsErrorFromInvalidBuildGradle": {
			parentDir:     "no-version",
			inputFile:     "build.gradle",
			expectedError: files.ErrGettingVersionFromBuildGradle,
			expected:      "",
		},
		"ReturnsVersionFromBuildGradleKTS": {
			parentDir:     "all",
			inputFile:     "build.gradle.kts",
			expectedError: nil,
			expected:      "0.9.12",
		},
		"ReturnsErrorFromInvalidBuildGradleKTS": {
			parentDir:     "no-version",
			inputFile:     "build.gradle.kts",
			expectedError: files.ErrGettingVersionFromBuildGradle,
			expected:      "",
		},
		"ReturnsVersionFromCargoTOML": {
			parentDir:     "all",
			inputFile:     "Cargo.toml",
			expectedError: nil,
			expected:      "2.14.741",
		},
		"ReturnsErrorFromInvalidCargoTOML": {
			parentDir:     "no-version",
			inputFile:     "Cargo.toml",
			expectedError: files.ErrGettingVersionFromTOML,
			expected:      "",
		},
		"ReturnsVersionFromCMakeLists": {
			parentDir:     "all",
			inputFile:     "CMakeLists.txt",
			expectedError: nil,
			expected:      "1.3.0",
		},
		"ReturnsErrorFromInvalidCMakeLists": {
			parentDir:     "no-version",
			inputFile:     "CMakeLists.txt",
			expectedError: files.ErrGettingVersionFromCMakeLists,
			expected:      "",
		},
		"ReturnsVersionFromPackageJSON": {
			parentDir:     "all",
			inputFile:     "package.json",
			expectedError: nil,
			expected:      "1.0.4",
		},
		"ReturnsErrorFromInvalidPackageJSON": {
			parentDir:     "no-version",
			inputFile:     "package.json",
			expectedError: files.ErrGettingVersionFromPackageJSON,
			expected:      "",
		},
		"ReturnsVersionFromPyprojectTOML": {
			parentDir:     "all",
			inputFile:     "pyproject.toml",
			expectedError: nil,
			expected:      "9.8.123456",
		},
		"ReturnsErrorFromInvalidPyprojectTOML": {
			parentDir:     "no-version",
			inputFile:     "pyproject.toml",
			expectedError: files.ErrGettingVersionFromTOML,
			expected:      "",
		},
		"ReturnsVersionFromSetupPy": {
			parentDir:     "all",
			inputFile:     "setup.py",
			expectedError: nil,
			expected:      "0.2.0",
		},
		"ReturnsErrorFromInvalidSetupPy": {
			parentDir:     "no-version",
			inputFile:     "setup.py",
			expectedError: files.ErrGettingVersionFromSetupPy,
			expected:      "",
		},
		"ReturnsVersionFromVERSIONFile": {
			parentDir:     "all",
			inputFile:     "VERSION",
			expectedError: nil,
			expected:      "6.6.6",
		},
		"ReturnsErrorFromInvalidVERSIONFile": {
			parentDir:     "no-version",
			inputFile:     "VERSION",
			expectedError: files.ErrGettingVersionFromVERSION,
			expected:      "",
		},
	}

	for name, testCase := range testCases {
		tc := testCase

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dir := filepath.Join("testdata", tc.parentDir)
			actual, err := files.GetVersionFromFile(dir, tc.inputFile)

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestGetVersionFromString(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		parentDir     string
		inputFile     string
		expectedError error
		expected      string
	}{
		"ReturnsVersionFromBUILDBazel": {
			parentDir:     "all",
			inputFile:     "BUILD.bazel",
			expectedError: nil,
			expected:      "0.16.4",
		},
		"ReturnsErrorFromInvalidBUILDBazel": {
			parentDir:     "no-version",
			inputFile:     "BUILD.bazel",
			expectedError: files.ErrGettingVersionFromBuildBazel,
			expected:      "",
		},
		"ReturnsErrorFromInvalidBazelModule": {
			parentDir:     "no-version",
			inputFile:     "MODULE.bazel",
			expectedError: files.ErrGettingVersionFromBazelModule,
			expected:      "",
		},
		"ReturnsVersionFromBuildGradle": {
			parentDir:     "all",
			inputFile:     "build.gradle",
			expectedError: nil,
			expected:      "1.3.0",
		},
		"ReturnsErrorFromInvalidBuildGradle": {
			parentDir:     "no-version",
			inputFile:     "build.gradle",
			expectedError: files.ErrGettingVersionFromBuildGradle,
			expected:      "",
		},
		"ReturnsVersionFromBuildGradleKTS": {
			parentDir:     "all",
			inputFile:     "build.gradle.kts",
			expectedError: nil,
			expected:      "0.9.12",
		},
		"ReturnsErrorFromInvalidBuildGradleKTS": {
			parentDir:     "no-version",
			inputFile:     "build.gradle.kts",
			expectedError: files.ErrGettingVersionFromBuildGradle,
			expected:      "",
		},
		"ReturnsVersionFromCargoTOML": {
			parentDir:     "all",
			inputFile:     "Cargo.toml",
			expectedError: nil,
			expected:      "2.14.741",
		},
		"ReturnsErrorFromInvalidCargoTOML": {
			parentDir:     "no-version",
			inputFile:     "Cargo.toml",
			expectedError: files.ErrGettingVersionFromTOML,
			expected:      "",
		},
		"ReturnsVersionFromSingleQuotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "version.ts",
			expectedError: nil,
			expected:      "0.0.10",
		},
		"ReturnsErrorFromInvalidBestEffortFile": {
			parentDir:     "no-version",
			inputFile:     "version.ts",
			expectedError: files.ErrGettingVersionBestEffort,
			expected:      "",
		},
		"ReturnsVersionFromDoubleQuotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "version.js",
			expectedError: nil,
			expected:      "1.5.0",
		},
		"ReturnsVersionFromUnquotedFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "app.conf",
			expectedError: nil,
			expected:      "0.3.2",
		},
		"ReturnsVersionFromYAMLFileWithBestEffort": {
			parentDir:     "all",
			inputFile:     "app.yaml",
			expectedError: nil,
			expected:      "1.4.2",
		},
		"ReturnsVersionFromChartYAML": {
			parentDir:     "all",
			inputFile:     "Chart.yaml",
			expectedError: nil,
			expected:      "0.1.0",
		},
		"ReturnsErrorFromInvalidChartYAML": {
			parentDir:     "no-version",
			inputFile:     "Chart.yaml",
			expectedError: files.ErrGettingVersionFromChartYAML,
			expected:      "",
		},
		"ReturnsVersionFromPackageJSON": {
			parentDir:     "all",
			inputFile:     "package.json",
			expectedError: nil,
			expected:      "1.0.4",
		},
		"ReturnsErrorFromInvalidPackageJSON": {
			parentDir:     "no-version",
			inputFile:     "package.json",
			expectedError: files.ErrGettingVersionFromPackageJSON,
			expected:      "",
		},
		"ReturnsVersionFromPyprojectTOML": {
			parentDir:     "all",
			inputFile:     "pyproject.toml",
			expectedError: nil,
			expected:      "9.8.123456",
		},
		"ReturnsErrorFromInvalidPyprojectTOML": {
			parentDir:     "no-version",
			inputFile:     "pyproject.toml",
			expectedError: files.ErrGettingVersionFromTOML,
			expected:      "",
		},
		"ReturnsVersionFromSetupPy": {
			parentDir:     "all",
			inputFile:     "setup.py",
			expectedError: nil,
			expected:      "0.2.0",
		},
		"ReturnsErrorFromInvalidSetupPy": {
			parentDir:     "no-version",
			inputFile:     "setup.py",
			expectedError: files.ErrGettingVersionFromSetupPy,
			expected:      "",
		},
		"ReturnsVersionFromVERSIONFile": {
			parentDir:     "all",
			inputFile:     "VERSION",
			expectedError: nil,
			expected:      "6.6.6",
		},
		"ReturnsErrorFromInvalidVERSIONFile": {
			parentDir:     "no-version",
			inputFile:     "VERSION",
			expectedError: files.ErrGettingVersionFromVERSION,
			expected:      "",
		},
		"ReturnsVersionWithPrefixFromBUILDBazel": {
			parentDir:     "prefixed",
			inputFile:     "BUILD.bazel",
			expectedError: nil,
			expected:      "v0.16.3",
		},
		"ReturnsVersionWithPrefixFromBuildGradle": {
			parentDir:     "prefixed",
			inputFile:     "build.gradle",
			expectedError: nil,
			expected:      "v1.2.83",
		},
		"ReturnsVersionWithPrefixFromBuildGradleKTS": {
			parentDir:     "prefixed",
			inputFile:     "build.gradle.kts",
			expectedError: nil,
			expected:      "v0.9.11",
		},
		"ReturnsVersionWithPrefixFromCargoTOML": {
			parentDir:     "prefixed",
			inputFile:     "Cargo.toml",
			expectedError: nil,
			expected:      "v2.14.740",
		},
		"ReturnsVersionWithPrefixFromCMakeLists": {
			parentDir:     "prefixed",
			inputFile:     "CMakeLists.txt",
			expectedError: nil,
			expected:      "v1.2.59",
		},
		"ReturnsVersionWithPrefixFromPackageJSON": {
			parentDir:     "prefixed",
			inputFile:     "package.json",
			expectedError: nil,
			expected:      "v1.0.3",
		},
		"ReturnsVersionWithPrefixFromPyprojectTOML": {
			parentDir:     "prefixed",
			inputFile:     "pyproject.toml",
			expectedError: nil,
			expected:      "v9.8.123455",
		},
		"ReturnsVersionWithPrefixFromSetupPy": {
			parentDir:     "prefixed",
			inputFile:     "setup.py",
			expectedError: nil,
			expected:      "v0.1.19",
		},
		"ReturnsVersionWithPrefixFromVERSIONFile": {
			parentDir:     "prefixed",
			inputFile:     "VERSION",
			expectedError: nil,
			expected:      "v6.6.5",
		},
		"ReturnsVersionWithPrefixFromBestEffortFile": {
			parentDir:     "prefixed",
			inputFile:     "version.ts",
			expectedError: nil,
			expected:      "v0.0.9",
		},
		"ReturnsVersionWithPrefixFromChartYAML": {
			parentDir:     "prefixed",
			inputFile:     "Chart.yaml",
			expectedError: nil,
			expected:      "v0.1.0",
		},
		"ReturnsVersionFromAndroidManifest": {
			parentDir:     "all",
			inputFile:     "AndroidManifest.xml",
			expectedError: nil,
			expected:      "2.14.741",
		},
		"ReturnsErrorFromInvalidAndroidManifest": {
			parentDir:     "no-version",
			inputFile:     "AndroidManifest.xml",
			expectedError: files.ErrGettingVersionFromAndroidManifest,
			expected:      "",
		},
		"ReturnsVersionWithPrefixFromAndroidManifest": {
			parentDir:     "prefixed",
			inputFile:     "AndroidManifest.xml",
			expectedError: nil,
			expected:      "v2.14.740",
		},
	}

	for name, testCase := range testCases {
		tc := testCase

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			content, err := os.ReadFile(filepath.Join("testdata", tc.parentDir, tc.inputFile))
			require.NoError(t, err)

			actual, err := files.GetVersionFromString(tc.inputFile, string(content))

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
