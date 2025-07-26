# Overwhelmer

> **⚠️ Prototype / Night Coding Project - Work in Progress**

A simple Go load testing tool console output.

## Origin Story

Started this during a late night coding session when I needed to load test a Kafka cluster with constant load for a few days. Existing tools were either too complex, didn't have the exact features I needed, or weren't fun to use. So I built this instead of sleeping. 🌙

The name "Overwhelmer" comes from wanting to overwhelm systems with load to see how they handle it.

## Quick Start

```bash
go build -o overwhelmer .
./overwhelmer --config examples/configs/example.yaml
```

## Features

- HTTP, SQL, and Kafka load testing
- Rate limiting requests per sec or concurrency modes
- Pretty TUI or console output
- JSON/XML/SQL data formats

## Example Config

```yaml
name: "my-test" 
plugin: "http"
duration: "30s"
requests_per_sec: 20

data:
  format: "json"
  source: "./examples/data/requests.json"

plugin_config:
  http:
    uri: "https://api.example.com"
    method: "POST"

metrics:
  reporter: "console" 
```

## Output

**TUI Mode**: WIP
**Console Mode**: Colored terminal output

That's it! 🚀