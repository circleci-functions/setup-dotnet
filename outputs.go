package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"

	"github.com/circleci-functions/setup-dotnet/dotnetdist"
	"github.com/circleci-functions/setup-dotnet/dotnetversion"
)

// outputs are the values the install command hands to later steps in the job,
// read with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "Exact version of the .NET SDK that dotnet uses in the working directory, such as 8.0.404. With several SDKs installed, that is the one global.json selects, else the newest. Not set when no SDK is installed."},
	{Name: "path", Type: "string", Description: "Directory .NET is installed in, which is also DOTNET_ROOT."},
}

// installed is what an install leaves for later steps.
type installed struct {
	Version string
	Path    string
}

// selectedSDK returns the SDK version dotnet picks in wd, falling back to the
// newest SDK in root when dotnet cannot say, as for another architecture's
// install. It is empty when root holds no SDK.
func selectedSDK(root, wd string) string {
	have := dotnetdist.Root(root).Versions(dotnetversion.SDK)
	if len(have) == 0 {
		return ""
	}
	cmd := dotnet(root, "--version")
	cmd.Dir = wd
	cmd.Stdout, cmd.Stderr = nil, nil
	if out, err := cmd.Output(); err == nil {
		if v := strings.TrimSpace(string(out)); v != "" {
			return v
		}
	}
	return have[0].String()
}

// setOutputs sets the outputs that have a value. A run outside a job is not
// an error.
func setOutputs(ctx context.Context, client *sdk.Client, res installed) error {
	if res.Version != "" {
		if err := setOutput(ctx, client, "version", res.Version); err != nil {
			return err
		}
	}
	if res.Path != "" {
		if err := setOutput(ctx, client, "path", res.Path); err != nil {
			return err
		}
	}
	return nil
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
