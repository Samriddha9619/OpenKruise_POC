# OpenKruise Readiness Gates POC

## Overview
This directory contains a Proof-of-Concept for implementing the Pod Readiness Gates strategy for OpenKruise Rollouts during a `Recreate` to `RollingUpdate` migration. 

## Files
- `main.go`: Contains a mock Mutating Webhook that listens on `/mutate-pods` to inject the `kruise.io/rollout-batch-ready` condition to incoming pods if they belong to a rollout.
- `controller.go`: Demonstrates how the OpenKruise Rollout controller will patch the Pod Status to flip the Readiness Gate from False to True once a batch should be released.

## How to Test
1. Compile the code:
   ```bash
   go mod tidy
   go build -o openpoc
   ```
2. Run the tests:
   ```bash
   go test -v ./...
   ```
3. Run the webhook:
   ```bash
   ./openpoc
   ```
4. Test against a mock k8s mutating webhook configuration.

