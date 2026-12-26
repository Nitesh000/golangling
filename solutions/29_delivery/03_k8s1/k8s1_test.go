package k8s1

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

//go:embed deployment.yaml
var source []byte

type probe struct {
	HTTPGet struct {
		Path string
		Port int
	} `yaml:"httpGet"`
}

type security struct {
	RunAsNonRoot bool `yaml:"runAsNonRoot"`
}

type deployment struct {
	Kind string
	Spec struct {
		Replicas int
		Selector struct {
			MatchLabels map[string]string `yaml:"matchLabels"`
		}
		Strategy struct {
			RollingUpdate struct {
				MaxUnavailable any `yaml:"maxUnavailable"`
			} `yaml:"rollingUpdate"`
		}
		Template struct {
			Metadata struct{ Labels map[string]string }
			Spec     struct {
				SecurityContext security `yaml:"securityContext"`
				Containers      []struct {
					Image string
					Env   []struct {
						Name, Value string
						ValueFrom   struct {
							SecretKeyRef struct{ Name, Key string } `yaml:"secretKeyRef"`
						} `yaml:"valueFrom"`
					}
					Resources       struct{ Requests, Limits map[string]string }
					LivenessProbe   probe    `yaml:"livenessProbe"`
					ReadinessProbe  probe    `yaml:"readinessProbe"`
					SecurityContext security `yaml:"securityContext"`
				}
			}
		}
	}
}

func load(t *testing.T) deployment {
	t.Helper()
	var d deployment
	require.NoError(t, yaml.Unmarshal(source, &d), "this isn't valid YAML. It is picky about spaces")
	require.Equal(t, "Deployment", d.Kind)
	require.Len(t, d.Spec.Template.Spec.Containers, 1)
	return d
}

func TestSelector(t *testing.T) {
	d := load(t)
	require.NotEmpty(t, d.Spec.Selector.MatchLabels)
	for k, v := range d.Spec.Selector.MatchLabels {
		assert.Equal(t, v, d.Spec.Template.Metadata.Labels[k], "the selector doesn't find the Pods by their label %q", k)
	}
}

func TestUpdatesWithoutOutage(t *testing.T) {
	d := load(t)
	assert.GreaterOrEqual(t, d.Spec.Replicas, 2, "with a single Pod each problem is an outage")
	assert.Contains(t, []any{0, "0%"}, d.Spec.Strategy.RollingUpdate.MaxUnavailable, "no Pod may be missing during an update")
	c := d.Spec.Template.Spec.Containers[0]
	assert.Equal(t, "/livez", c.LivenessProbe.HTTPGet.Path)
	assert.Equal(t, 8080, c.LivenessProbe.HTTPGet.Port)
	assert.Equal(t, "/readyz", c.ReadinessProbe.HTTPGet.Path)
	assert.Equal(t, 8080, c.ReadinessProbe.HTTPGet.Port)
}

func TestImage(t *testing.T) {
	_, tag, ok := strings.Cut(load(t).Spec.Template.Spec.Containers[0].Image, "shop:")
	assert.True(t, ok && tag != "" && tag != "latest", "which version is running? With latest nobody knows")
}

func TestResources(t *testing.T) {
	c := load(t).Spec.Template.Spec.Containers[0]
	assert.NotEmpty(t, c.Resources.Requests["cpu"])
	assert.NotEmpty(t, c.Resources.Requests["memory"])
	assert.NotEmpty(t, c.Resources.Limits["memory"], "a leak could take the whole machine down")
	found := false
	for _, e := range c.Env {
		found = found || e.Name == "GOMEMLIMIT" && strings.HasSuffix(e.Value, "iB")
	}
	assert.True(t, found, "GOMEMLIMIT is missing (Go writes MiB, Kubernetes Mi)")
}

func TestSafety(t *testing.T) {
	d := load(t)
	c := d.Spec.Template.Spec.Containers[0]
	assert.True(t, d.Spec.Template.Spec.SecurityContext.RunAsNonRoot || c.SecurityContext.RunAsNonRoot, "runAsNonRoot is missing")
	found := false
	for _, e := range c.Env {
		if e.Name == "DB_PASSWORD" {
			found = true
			assert.Empty(t, e.Value, "the password is readable for everybody who sees this file")
			assert.Equal(t, "shop", e.ValueFrom.SecretKeyRef.Name)
			assert.Equal(t, "db-password", e.ValueFrom.SecretKeyRef.Key)
		}
	}
	assert.True(t, found, "the program still needs DB_PASSWORD")
}
