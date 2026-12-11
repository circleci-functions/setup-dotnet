# Changelog

All notable changes to setup-dotnet will be documented in this file. Each release's section is added
by its release PR (see [RELEASE.md](RELEASE.md)) and becomes its GitHub release notes.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0] - 2026-12-11

### What's Changed
* Stop passing a GitHub token to CI to download the toolkit by @stiyyagura0901 in https://github.com/circleci-functions/setup-dotnet/pull/3
* Publish a pre-release from a branch with a pipeline parameter by @stiyyagura0901 in https://github.com/circleci-functions/setup-dotnet/pull/8
* Set the installed SDK version and install path as step outputs by @mangyau in https://github.com/circleci-functions/setup-dotnet/pull/16

### New Contributors
* @mangyau made their first contribution in https://github.com/circleci-functions/setup-dotnet/pull/16

**Full Changelog**: https://github.com/circleci-functions/setup-dotnet/compare/v0.1.0...v0.2.0

## [0.1.0]

First release: installs .NET SDKs and runtimes, caches NuGet packages, and restores and tests .NET projects.
