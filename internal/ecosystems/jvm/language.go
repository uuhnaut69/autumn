// Package jvm is the JVM ecosystem: the Java and Kotlin languages, the
// Maven and Gradle build systems, wrappers and source layout, shared by
// every JVM stack.
package jvm

import "fmt"

// LanguageID identifies a JVM language.
type LanguageID string

// Supported languages.
const (
	Java   LanguageID = "java"
	Kotlin LanguageID = "kotlin"
)

// Language describes a JVM language's source layout.
type Language struct {
	ID        LanguageID
	Name      string
	SourceDir string // directory under src/main and src/test
	Ext       string // source file extension, with the dot
}

// LanguageFor returns the language with the given ID.
func LanguageFor(id LanguageID) (Language, error) {
	switch id {
	case Java:
		return Language{ID: Java, Name: "Java", SourceDir: "java", Ext: ".java"}, nil
	case Kotlin:
		return Language{ID: Kotlin, Name: "Kotlin", SourceDir: "kotlin", Ext: ".kt"}, nil
	default:
		return Language{}, fmt.Errorf("jvm: unknown language %q", id)
	}
}

// BuildSystemID identifies a build system.
type BuildSystemID string

// Supported build systems.
const (
	GradleKotlin BuildSystemID = "gradle-kotlin"
	GradleGroovy BuildSystemID = "gradle-groovy"
	Maven        BuildSystemID = "maven"
)

func (b BuildSystemID) title() string {
	switch b {
	case GradleKotlin:
		return "Gradle (Kotlin DSL)"
	case GradleGroovy:
		return "Gradle (Groovy DSL)"
	case Maven:
		return "Maven"
	default:
		return string(b)
	}
}
