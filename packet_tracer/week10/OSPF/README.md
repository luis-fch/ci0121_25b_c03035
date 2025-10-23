# OSPF: Basic OSPF Configuration Lab

## Objectives

Upon completion of this lab, you will be able to:

- Cable a network according to the Topology Diagram
- Erase the startup configuration and reload a router to the default state
- Perform basic configuration tasks on a router
- Configure and activate interfaces
- Configure OSPF routing on all routers
- Configure OSPF router IDs
- Verify OSPF routing using show commands
- Configure a static default route
- Propagate default route to OSPF neighbors
- Configure OSPF Hello and Dead Timers
- Configure OSPF on a Multi-access network
- Configure OSPF priority
- Understand the OSPF election process
- Document the OSPF configuration

## File

In the `OSPF.pka` file you will be able to verify that the activity was completed, following all the instructions in the instruction file.

## Passwords

```bash
class # EXEC
cisco # console
cisco # VTY
```

## Answers to the instruction questions

### Task 6: Configure OSPF Router IDs

#### What is the router ID for R1?

```bash
R1#show ip protocols

Routing Protocol is "ospf 1"
  Outgoing update filter list for all interfaces is not set 
  Incoming update filter list for all interfaces is not set 
  Router ID 192.168.10.5
  Number of areas in this router is 1. 1 normal 0 stub 0 nssa
  Maximum path: 4
  # The rest of the output is omitted
```

We can see that the `Router ID` is: `192.168.10.5`

#### What is the router ID for R2?

```bash
R2#show ip ospf
 Routing Process "ospf 1" with ID 192.168.10.9
 Supports only single TOS(TOS0) routes
 # The rest of the output is omitted
```

We can see that the `Router ID` is: `192.168.10.9`

#### What is the router ID for R3?

```bash
R3#show ip ospf interface

FastEthernet0/0 is up, line protocol is up
  Internet address is 172.16.1.33/29, Area 0
  Process ID 1, Router ID 192.168.10.10, Network Type BROADCAST, Cost: 1
  Transmit Delay is 1 sec, State DR, Priority 1
  # The rest of the output is omitted
```

We can see that the `Router ID` is: `192.168.10.10`

#### When the router is reloaded, what is the router ID for R1?

The new `router ID` is: `10.1.1.1`

```bash
R1#show ip protocols

Routing Protocol is "ospf 1"
  Outgoing update filter list for all interfaces is not set 
  Incoming update filter list for all interfaces is not set 
  Router ID 10.1.1.1
  # The rest of the output is omitted
```

#### When the router is reloaded, what is the router ID for R2?

The new `router ID` is: `10.2.2.2`

```bash
R2#show ip protocols

Routing Protocol is "ospf 1"
  Outgoing update filter list for all interfaces is not set 
  Incoming update filter list for all interfaces is not set 
  Router ID 10.2.2.2
  # The rest of the output is omitted
```

#### When the router is reloaded, what is the router ID for R3?

The new `router ID` is: `10.3.3.3`

```bash
R3#show ip protocols

Routing Protocol is "ospf 1"
  Outgoing update filter list for all interfaces is not set 
  Incoming update filter list for all interfaces is not set 
  Router ID 10.3.3.3
  # The rest of the output is omitted
```
