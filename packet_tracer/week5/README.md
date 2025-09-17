# Practical work in Packet Tracer - Week 5

## Statement

The work consists of six Packet Tracer exercises/activities. Some of these include questions in addition to the practical part. In this README you will find the answers (if required), and in the `.pka` files you can verify that the activity was completed.

## Gateway.pka

### What is the default gateway address?

The *default gateway* corresponds to: `172.16.255.254`

### Use the ping command to verify connectivity with IP address 127.0.0.1

#### Was the ping successful?

Yes, it was.

### Use the ping command to ping different IP addresses on the 127.0.0.0 network, 127.10.1.1, and 127.255.255.255

#### Were responses successful? If not, why?

Yes, they were successful.

## Route.pka

### How is IP mask information displayed in a router routing table?

The output obtained corresponds to:

```cmd
R2-Central#show ip route
Codes: C - connected, S - static, I - IGRP, R - RIP, M - mobile, B - BGP
       D - EIGRP, EX - EIGRP external, O - OSPF, IA - OSPF inter area
       N1 - OSPF NSSA external type 1, N2 - OSPF NSSA external type 2
       E1 - OSPF external type 1, E2 - OSPF external type 2, E - EGP
       i - IS-IS, L1 - IS-IS level-1, L2 - IS-IS level-2, ia - IS-IS inter area
       * - candidate default, U - per-user static route, o - ODR
       P - periodic downloaded static route

Gateway of last resort is 10.10.10.6 to network 0.0.0.0

     10.0.0.0/30 is subnetted, 1 subnets
C       10.10.10.4 is directly connected, Serial0/0/0
C    172.16.0.0/16 is directly connected, FastEthernet0/0
S*   0.0.0.0/0 [1/0] via 10.10.10.6
```

## Ping-Traceroute.pka

There are no questions to answer.

## ICMP.pka

There are no questions to answer.

## ARP.pka

There are no questions to answer.

## MAC-Table.pka

There are no questions to answer.
