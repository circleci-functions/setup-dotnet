package main

import (
	"context"
	"slices"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name string
		res  installed
		want map[string]any
	}{
		{
			name: "an SDK in a root",
			res:  installed{Version: "8.0.404", Path: "/home/circleci/.dotnet"},
			want: map[string]any{"version": "8.0.404", "path": "/home/circleci/.dotnet"},
		},
		{
			name: "a root without an SDK",
			res:  installed{Path: "/home/circleci/.dotnet"},
			want: map[string]any{"path": "/home/circleci/.dotnet"},
		},
		{
			name: "nothing to set",
			want: map[string]any{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.res))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestSetOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), installed{Version: "8.0.404", Path: "/dotnet"}))
	for name := range srv.Outputs() {
		assert.Check(t, slices.ContainsFunc(outputs, func(o functionyaml.Output) bool { return o.Name == name }), "output %q is not declared", name)
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-dotnet", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
