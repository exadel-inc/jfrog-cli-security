package java

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jfrog/jfrog-cli-core/v2/utils/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateSettingsXmlWithSnapshotRepo(t *testing.T) {
	server := &config.ServerDetails{ArtifactoryUrl: "https://acme.jfrog.io/artifactory/", User: "user", Password: "pass"}
	testCases := []struct {
		name         string
		snapshotRepo string
		expected     []string
		unexpected   []string
	}{
		{
			name:       "releases repo serves everything when no snapshot repo is configured",
			expected:   []string{"<mirrorOf>*</mirrorOf>", "<enabled>true</enabled>"},
			unexpected: []string{"artifactory-snapshots", "<enabled>false</enabled>"},
		},
		{
			name:         "snapshots resolve from the snapshot repo",
			snapshotRepo: "maven-snapshots-vir",
			expected: []string{
				"<mirrorOf>*,!artifactory-snapshots</mirrorOf>",
				"<id>artifactory-snapshots</id>",
				"<url>https://acme.jfrog.io/artifactory/maven-snapshots-vir</url>",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			manager := NewMavenDepTreeManager(&DepTreeParams{Server: server, DepsRepo: "maven-releases-vir", SnapshotRepo: testCase.snapshotRepo}, Tree)
			tempDir, clear, err := manager.CreateTempDirWithSettingsXmlIfNeeded()
			require.NoError(t, err)
			defer func() { assert.NoError(t, clear()) }()

			content, err := os.ReadFile(filepath.Join(tempDir, settingsXmlFile))
			require.NoError(t, err)
			settings := string(content)
			assert.Contains(t, settings, "<url>https://acme.jfrog.io/artifactory/maven-releases-vir</url>")
			for _, s := range testCase.expected {
				assert.Contains(t, settings, s)
			}
			for _, s := range testCase.unexpected {
				assert.NotContains(t, settings, s)
			}
		})
	}
}
