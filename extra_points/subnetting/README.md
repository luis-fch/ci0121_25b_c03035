# Sub-netting Calculator

<!-- TOC -->
* [Sub-netting Calculator](#sub-netting-calculator)
  * [Prerequisites](#prerequisites)
  * [Usage](#usage)
    * [Default Execution](#default-execution)
    * [Custom Sub-netting](#custom-sub-netting)
      * [Syntax](#syntax)
    * [Example 1](#example-1)
    * [Example 2](#example-2)
    * [Command line flags](#command-line-flags)
<!-- TOC -->

This is a simple Command Line Interface (CLI) tool written in Go that calculates
subnet masks and IP ranges. It automatically sizes subnets based on the number
of hosts required and handles address alignment.

## Prerequisites

You need to have Go installed on your machine to run this program.
You can verify your installation by running `go version` in your terminal.

## Usage

You can run the program directly using the `go run` command.

### Default Execution

Running without arguments uses the default values from the homework 10 exercise
(Base IP: 192.168.24.0, default ranges).

```bash
go run main.go
```

Output:

```bash
Name   Needed   Allocated   Mask   Subnet Address   Broadcast        Usable Range
----   ------   ---------   ----   --------------   ---------        ------------
B      127      256         /24    192.168.24.0     192.168.24.255   192.168.24.1 - 192.168.24.254
E      63       128         /25    192.168.25.0     192.168.25.127   192.168.25.1 - 192.168.25.126
A      16       32          /27    192.168.25.128   192.168.25.159   192.168.25.129 - 192.168.25.158
C      30       32          /27    192.168.25.160   192.168.25.191   192.168.25.161 - 192.168.25.190
D      15       32          /27    192.168.25.192   192.168.25.223   192.168.25.193 - 192.168.25.222
F      7        16          /28    192.168.25.224   192.168.25.239   192.168.25.225 - 192.168.25.238
```

### Custom Sub-netting

You can specify your own base IP and list of subnet requirements.

#### Syntax

- base: The starting network address.

- ranges: A comma-separated list of Name:Hosts (e.g., Sales:50,IT:10).

- order: Sort order for allocation (desc for largest-to-smallest, asc for
smallest-to-largest).

### Example 1

```
go run main.go -base 10.0.0.0 -ranges "HR:50,IT:10,Sales:200,Dev:30"
```

### Example 2

By default, the tool sorts requests from largest to smallest to optimize address
space usage. You can force it to allocate smallest to largest
(which may result in gaps/padding) using `-order asc`.

```
go run main.go -order asc
```

### Command line flags

| Flag      | Description                                 | Default                       |
|-----------|---------------------------------------------|-------------------------------|
| `-base`   | The starting Base IP address                | 192.168.24.0                  |
| `-ranges` | List of subnets defined as Name:HostCount   | A:16,B:127,C:30,D:15,E:63,F:7 |
| `-order`  | Sort order for allocation (`desc` or `asc`) | desc                          |
