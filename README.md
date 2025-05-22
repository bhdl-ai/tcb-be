# tcb-be

## Introduction

## Installation

### Prerequisites

- [Go 1.23](https://golang.org/dl/)

### Install

Install go swag

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```
Generate swagger docs

```bash
make swagger
```

Build api

```bash
make build
```

Run api (after build) 
```bash 
make run-api
```
or 
```bash
build/tcb api
```
