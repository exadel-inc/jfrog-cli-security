package java

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/beevik/etree"
	"github.com/jfrog/jfrog-cli-core/v2/utils/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearProxyEnv(t *testing.T) {
	for _, name := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "NO_PROXY", "no_proxy"} {
		t.Setenv(name, "")
	}
}

func createMavenSettingsXml(t *testing.T, mdt *MavenDepTreeManager) *etree.Element {
	tempDir, clear, err := mdt.CreateTempDirWithSettingsXmlIfNeeded()
	require.NoError(t, err)
	defer func() { assert.NoError(t, clear()) }()
	doc := etree.NewDocument()
	require.NoError(t, doc.ReadFromFile(filepath.Join(tempDir, settingsXmlFile)))
	return doc.SelectElement("settings")
}

func TestMavenSettingsXmlProxiesFromEnv(t *testing.T) {
	clearProxyEnv(t)
	t.Setenv("HTTPS_PROXY", "http://user:p%26ss@secure-proxy.example.com:8443")
	t.Setenv("http_proxy", "plain-proxy.example.com")
	t.Setenv("NO_PROXY", "localhost, .internal.example.com")

	mdt := NewMavenDepTreeManager(&DepTreeParams{DepsRepo: "maven-remote", Server: &config.ServerDetails{ArtifactoryUrl: "https://acme.jfrog.io/artifactory/", User: "admin", Password: "pass"}}, Tree)
	proxies := createMavenSettingsXml(t, mdt).FindElements("proxies/proxy")
	require.Len(t, proxies, 2)

	expected := []map[string]string{
		{"id": "jfrog-https-proxy", "active": "true", "protocol": "https", "host": "secure-proxy.example.com", "port": "8443", "username": "user", "password": "p&ss", "nonProxyHosts": "localhost|*.internal.example.com"},
		{"id": "jfrog-http-proxy", "active": "true", "protocol": "http", "host": "plain-proxy.example.com", "port": "80", "nonProxyHosts": "localhost|*.internal.example.com"},
	}
	for i, proxy := range proxies {
		actual := map[string]string{}
		for _, child := range proxy.ChildElements() {
			actual[child.Tag] = child.Text()
		}
		assert.Equal(t, expected[i], actual)
	}
}

func TestMavenSettingsXmlWithoutProxyEnv(t *testing.T) {
	clearProxyEnv(t)
	mdt := NewMavenDepTreeManager(&DepTreeParams{DepsRepo: "maven-remote", Server: &config.ServerDetails{ArtifactoryUrl: "https://acme.jfrog.io/artifactory/", User: "admin", Password: "pass"}}, Tree)
	assert.Nil(t, createMavenSettingsXml(t, mdt).SelectElement("proxies"))
}

func TestCurationMavenSettingsXmlProxies(t *testing.T) {
	testCases := []struct {
		name          string
		userSettings  string
		expectedHosts []string
	}{
		{
			name:          "user settings without proxies get env proxy",
			userSettings:  `<settings><mirrors/></settings>`,
			expectedHosts: []string{"env-proxy.example.com"},
		},
		{
			name:          "user proxies are kept and env proxy is not added",
			userSettings:  `<settings><proxies><proxy><id>mine</id><host>user-proxy.example.com</host><port>3128</port></proxy></proxies></settings>`,
			expectedHosts: []string{"user-proxy.example.com"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clearProxyEnv(t)
			t.Setenv("HTTPS_PROXY", "https://env-proxy.example.com")
			userSettingsPath := filepath.Join(t.TempDir(), settingsXmlFile)
			require.NoError(t, os.WriteFile(userSettingsPath, []byte(tc.userSettings), 0600))

			mdt := NewMavenDepTreeManager(&DepTreeParams{DepsRepo: "maven-remote", IsCurationCmd: true, Server: &config.ServerDetails{ArtifactoryUrl: "https://acme.jfrog.io/artifactory/"}}, Tree)
			mdt.userSettingsXmlPath = userSettingsPath
			var hosts []string
			for _, proxy := range createMavenSettingsXml(t, mdt).FindElements("proxies/proxy") {
				hosts = append(hosts, proxy.SelectElement("host").Text())
			}
			assert.Equal(t, tc.expectedHosts, hosts)
		})
	}
}
