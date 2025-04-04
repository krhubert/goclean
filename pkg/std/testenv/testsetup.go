package testenv

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"testing"
)

// init initializes the stack flag.
func init() {
	envHelp := fmt.Sprintf("environment to run tests on. One of: %s, %s, %s",
		Container, Shared, Local)
	flag.TextVar(&testEnv, "env", Container, envHelp)

	typeHelp := fmt.Sprintf("type of test to run. One of: %s, %s",
		Integration, E2E)
	flag.TextVar(&testType, "type", Undefined, typeHelp)
}

// LoadEnv loads the stack and mode from environment variables.
// some tooling like dlv does not support flag parsing, this is why
// default values may be read from environment variables. At the same time
// it's good to have a way to override the default values via flags and this
// should be the preferred way to configure tests, because flags are more
// aligned with go tooling approach.
func LoadEnv() {
	if e, ok := os.LookupEnv("TEST_ENV"); ok {
		if err := testEnv.UnmarshalText([]byte(e)); err != nil {
			fmt.Fprintf(os.Stderr, "invalid TEST_ENV value: %q\n", e)
			os.Exit(1)
		}
	}
	if e, ok := os.LookupEnv("TEST_TYPE"); ok {
		if err := testType.UnmarshalText([]byte(e)); err != nil {
			fmt.Fprintf(os.Stderr, "invalid TEST_TYPE value: %q\n", e)
			os.Exit(1)
		}
	}
}

// Env represents the environment in which tests are run.
type Env string

const (
	// Container runs tests in fresh docker containers on each run.
	// This is the default environment for tests.
	Container Env = "container"

	// Shared is similar to isolated, but the containers are not removed
	// after each run and are shared between tests. They are only created
	// if they do not already exist.
	Shared Env = "shared"

	// Local runs tests on the local development environment.
	// This requires our backend to be running locally.
	// You can run it either via docker-compose or by running the
	// backend binary directly.
	Local Env = "local"

	// Staging runs tests on the staging environment.
	Staging Env = "staging"

	// Production runs tests on the production environment.
	Production Env = "production"
)

// UnmarshalText implements encoding.TextUnmarshaler for flag parsing.
func (e *Env) UnmarshalText(text []byte) error {
	switch Env(text) {
	case Container, Shared, Local:
		*e = Env(text)
	case "":
		// keep the default value set during variable initialization.
	default:
		return fmt.Errorf("invalid stack: %q", text)
	}
	return nil
}

// MarshalText implements encoding.TextMarshaler for flag parsing.
func (e Env) MarshalText() ([]byte, error) {
	return []byte(e), nil
}

func (e Env) String() string {
	return string(e)
}

// testEnv is the default environment for tests.
var testEnv Env = Container

// TestEnv returns the current environment.
func TestEnv() Env {
	return testEnv
}

// IsContainer returns true if the current env is isolated.
func IsContainer() bool {
	return testEnv == Container
}

// IsShared returns true if the current env is shared.
func IsShared() bool {
	return testEnv == Shared
}

// IsLocal returns true if the current env is local.
func IsLocal() bool {
	return testEnv == Local
}

// SkipEnv skips the test if the current env matches any of
// the provided stacks.
func SkipEnv(t *testing.T, env Env, envs ...Env) {
	t.Helper()
	if env == testEnv || slices.Contains(envs, testEnv) {
		t.Skipf("skipping test on stack %s", testEnv)
	}
}

// Type represents the mode in which tests are run.
// tests for each mode live in their own directory.
// This is why you don't see a Skip function based on the mode.
type Type string

const (
	// Undefined is placeholder for the default value.
	// This is not a valid mode and TestMain should log an error
	// if mode is not set.
	Undefined Type = "undefined"

	// Integration runs integration tests.
	Integration Type = "integration"

	// E2E runs tests.
	E2E Type = "e2e"
)

// UnmarshalText implements encoding.TextUnmarshaler for flag parsing.
func (t *Type) UnmarshalText(text []byte) error {
	switch Type(text) {
	case Integration, E2E:
		*t = Type(text)
	default:
		return fmt.Errorf("invalid test mode %q", text)
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler for flag parsing.
func (t Type) MarshalText() ([]byte, error) {
	return []byte(t), nil
}

func (t Type) String() string {
	return string(t)
}

// testType to run tests in.
var testType Type = Undefined

// TestType returns the current test type.
func TestType() Type {
	return testType
}

// IsIntegration returns true if the current test type is integration.
func IsIntegration() bool {
	return testType == Integration
}

// IsE2E returns true if the current test type is e2e.
func IsE2E() bool {
	return testType == E2E
}
