package jsonschema

import (
	"errors"
	"io"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Schema is a compiled JSON Schema isolated from the third-party
// implementation.
type Schema jsonschema.Schema

// Resource is one schema document registered with the compiler.
type Resource struct {
	URL      string
	Document any
}

// Issue is the most useful single validation failure for caller diagnostics.
type Issue struct {
	Path    string
	Message string
}

// UnmarshalJSON decodes JSON into the representation expected by this package's
// validator.
func UnmarshalJSON(r io.Reader) (any, error) {
	return jsonschema.UnmarshalJSON(r)
}

// CompileAll compiles locs with JSON Schema format assertion enabled.
func CompileAll(resources []Resource, locs []string) (map[string]*Schema, error) {
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	for _, resource := range resources {
		if err := compiler.AddResource(resource.URL, resource.Document); err != nil {
			return nil, err
		}
	}
	schemas := make(map[string]*Schema, len(locs))
	for _, loc := range locs {
		schema, err := compiler.Compile(loc)
		if err != nil {
			return nil, err
		}
		schemas[loc] = (*Schema)(schema)
	}
	return schemas, nil
}

// Validate validates inst against s.
func (s *Schema) Validate(inst any) error {
	return (*jsonschema.Schema)(s).Validate(inst)
}

// FirstIssue returns a compact diagnostic for err.
func FirstIssue(err error) Issue {
	var validationErr *jsonschema.ValidationError
	if errors.As(err, &validationErr) {
		if issue, ok := firstOutputIssue(validationErr.BasicOutput()); ok {
			return issue
		}
	}
	return Issue{
		Path:    "/",
		Message: err.Error(),
	}
}

func firstOutputIssue(unit *jsonschema.OutputUnit) (Issue, bool) {
	if unit == nil {
		return Issue{}, false
	}
	if unit.Error != nil {
		return Issue{
			Path:    instanceLocation(unit.InstanceLocation),
			Message: unit.Error.String(),
		}, true
	}
	for i := range unit.Errors {
		if issue, ok := firstOutputIssue(&unit.Errors[i]); ok {
			return issue, true
		}
	}
	return Issue{}, false
}

func instanceLocation(path string) string {
	if path == "" {
		return "/"
	}
	return path
}
