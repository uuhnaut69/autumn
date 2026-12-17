package jvm

import (
	"fmt"
	"slices"
)

// KotlinSettings configure Kotlin compilation; they apply when the build's
// language is Kotlin.
type KotlinSettings struct {
	Version         string
	CompilerArgs    []string
	CompilerPlugins []string // IDs such as "spring" or "jpa"
}

// AddKotlinCompilerArg adds a Kotlin compiler argument once.
func (b *Build) AddKotlinCompilerArg(arg string) {
	if !slices.Contains(b.Kotlin.CompilerArgs, arg) {
		b.Kotlin.CompilerArgs = append(b.Kotlin.CompilerArgs, arg)
	}
}

// AddKotlinCompilerPlugin enables a Kotlin compiler plugin once.
func (b *Build) AddKotlinCompilerPlugin(id string) {
	if !slices.Contains(b.Kotlin.CompilerPlugins, id) {
		b.Kotlin.CompilerPlugins = append(b.Kotlin.CompilerPlugins, id)
	}
}

// kotlinCompilerPlugin is how each build system enables one Kotlin
// compiler plugin.
type kotlinCompilerPlugin struct {
	gradlePlugin  string // Gradle plugin ID
	mavenArtifact string // kotlin-maven-plugin dependency
}

func kotlinCompilerPluginFor(id string) (kotlinCompilerPlugin, error) {
	switch id {
	case "spring":
		return kotlinCompilerPlugin{"org.jetbrains.kotlin.plugin.spring", "kotlin-maven-allopen"}, nil
	case "jpa":
		return kotlinCompilerPlugin{"org.jetbrains.kotlin.plugin.jpa", "kotlin-maven-noarg"}, nil
	default:
		return kotlinCompilerPlugin{}, fmt.Errorf("jvm: unknown Kotlin compiler plugin %q", id)
	}
}

// kotlinGradlePlugins returns the Kotlin JVM plugin and one plugin per
// compiler plugin, all at the Kotlin version.
func kotlinGradlePlugins(k *KotlinSettings) ([]Plugin, error) {
	out := []Plugin{{ID: "org.jetbrains.kotlin.jvm", Version: k.Version}}
	for _, id := range k.CompilerPlugins {
		cp, err := kotlinCompilerPluginFor(id)
		if err != nil {
			return nil, err
		}
		out = append(out, Plugin{ID: cp.gradlePlugin, Version: k.Version})
	}
	return out, nil
}

// kotlinMavenArtifacts returns the kotlin-maven-plugin dependencies the
// compiler plugins need, once each.
func kotlinMavenArtifacts(k *KotlinSettings) ([]string, error) {
	var out []string
	for _, id := range k.CompilerPlugins {
		cp, err := kotlinCompilerPluginFor(id)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, cp.mavenArtifact) {
			out = append(out, cp.mavenArtifact)
		}
	}
	return out, nil
}
