package whatever

import "github.com/opentofu/hcl/v2"

// TestFile represents a single test file within a tofu test execution.
//
// A test file is made up of a sequential list of run blocks, each designating
// a command to execute and a series of validations to check after the command.
type TestFile struct {
	// Variables defines a set of global variable definitions that should be set
	// for every run block within the test file.
	Variables map[string]hcl.Expression `hcl:"variables" singular,just_variables,range:"VariablesDeclRange"`

	// Providers defines a set of providers that are available to run blocks
	// within this test file.
	//
	// If empty, tests should use the default providers for the module under
	// test.
	Providers map[string]*Provider `hcl:"provider"`

	// Runs defines the sequential list of run blocks that should be executed in
	// order.
	Runs []*TestRun `hcl:"run"`

	// OverrideResources is a list of resources to be overridden with static values.
	// Underlying providers shouldn't be called for overridden resources.
	OverrideResources []*OverrideResource `hcl:"override_resource,override_data"`

	// OverrideModules is a list of modules to be overridden with static values.
	// Underlying modules shouldn't be called.
	OverrideModules []*OverrideModule `hcl:"override_module"`

	// MockProviders is a map of providers that should be mocked. It is merged
	// with Providers map to use later when instantiating provider instance.
	MockProviders map[string]*MockProvider `hcl"mock_providers"`

	VariablesDeclRange hcl.Range
}
