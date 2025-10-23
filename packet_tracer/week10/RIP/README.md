# RIPv2 Basic Configuration Lab

## Objectives

Upon completion of this lab, you will be able to:

- Cable a network according to the Topology Diagram.
- Load provided scripts onto the routers.
- Examine the current status of the network.
- Configure RIPv2 on all routers.
- Examine the automatic summarization of routes.
- Examine routing updates with debug ip rip.
- Disable automatic summarization.
- Examine the routing tables.
- Verify network connectivity.
- Document the RIPv2 configuration.

## Files

In the `RIPv2.pka` file you will be able to verify that the activity was completed, following all the instructions in the instruction file.

## Answers to the instruction questions

### Task 3: Examine the Current Status of the Network

#### From the R2 router, how many ICMP messages are successful when pinging PC1?

Using the `ping 172.30.1.10` command from `R2`, the following output was obtained:

```bash
R2#ping 172.30.1.10

Type escape sequence to abort.
Sending 5, 100-byte ICMP Echos to 172.30.1.10, timeout is 2 seconds:
U!.!U
Success rate is 40 percent (2/5), round-trip min/avg/max = 15/54/50 ms
```

Therefore, only two out of five `ICMP` messages were successful.

#### From the R2 router, how many ICMP messages are successful when pinging PC4?

Using the `ping 172.30.100.10` command from `R2`, the following output was obtained:

```bash
R2#ping 172.30.100.10

Type escape sequence to abort.
Sending 5, 100-byte ICMP Echos to 172.30.100.10, timeout is 2 seconds:
U.U!.
Success rate is 20 percent (1/5), round-trip min/avg/max = 10/93/54 ms
```

In this case, only one out of five `ICMP` messages was successful.

#### From the PC1, is it possible to ping PC2?

Yes, using `ping 172.30.2.10` from `PC1`, the following output was obtained:

```bash
C:\>ping 172.30.2.10 

Pinging 172.30.2.10 with 32 bytes of data:

Reply from 172.30.2.10: bytes=32 time<1ms TTL=127
Reply from 172.30.2.10: bytes=32 time<1ms TTL=127
Reply from 172.30.2.10: bytes=32 time<1ms TTL=127
Reply from 172.30.2.10: bytes=32 time<1ms TTL=127

Ping statistics for 172.30.2.10:
    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),
Approximate round trip times in milli-seconds:
    Minimum = 0ms, Maximum = 0ms, Average = 0ms
```

**What is the success rate?**  
In this case, it is $100 \%$.

#### From the PC1, is it possible to ping PC3?

Yes, but there was packet loss.

```bash
C:\>ping 10.1.0.10

Pinging 10.1.0.10 with 32 bytes of data:

Request timed out.
Reply from 10.1.0.10: bytes=32 time=13ms TTL=126
Request timed out.
Reply from 10.1.0.10: bytes=32 time=1ms TTL=126

Ping statistics for 10.1.0.10:
    Packets: Sent = 4, Received = 2, Lost = 2 (50% loss),
Approximate round trip times in milli-seconds:
    Minimum = 1ms, Maximum = 13ms, Average = 7ms
```

**What is the success rate?**  
In this case, it is $50 \%$.

#### From the PC1, is it possible to ping PC4?

It was not possible.

```bash
C:\>ping 172.30.100.10 

Pinging 172.30.100.10 with 32 bytes of data:

Reply from 172.30.1.1: Destination host unreachable.
Request timed out.
Reply from 172.30.1.1: Destination host unreachable.
Reply from 172.30.1.1: Destination host unreachable.

Ping statistics for 172.30.100.10:
    Packets: Sent = 4, Received = 0, Lost = 4 (100% loss)
```

**What is the success rate?**
It is $0 \%$.

#### From the PC4, is it possible to ping PC2?

It was not possible.

```bash
C:\>ping 172.30.2.10

Pinging 172.30.2.10 with 32 bytes of data:

Reply from 172.30.100.1: Destination host unreachable.
Reply from 172.30.100.1: Destination host unreachable.
Reply from 172.30.100.1: Destination host unreachable.
Reply from 172.30.100.1: Destination host unreachable.

Ping statistics for 172.30.2.10:
    Packets: Sent = 4, Received = 0, Lost = 4 (100% loss),
```

**What is the success rate?**
It is $0 \%$.

#### From the PC4, is it possible to ping PC3?

Yes, but there was packet loss.

```bash
C:\>ping 10.1.0.10

Pinging 10.1.0.10 with 32 bytes of data:

Reply from 10.1.0.10: bytes=32 time=33ms TTL=126
Request timed out.
Reply from 10.1.0.10: bytes=32 time=15ms TTL=126
Request timed out.

Ping statistics for 10.1.0.10:
    Packets: Sent = 4, Received = 2, Lost = 2 (50% loss),
Approximate round trip times in milli-seconds:
    Minimum = 15ms, Maximum = 33ms, Average = 24ms
```

**What is the success rate?**  
In this case, it is $50 \%$.

### Task 5: Examine the Automatic Summarization of Routes

Use the output of the `debug ip rip` command to answer the following questions:

#### What entries are included in the RIP updates sent out from R3?

After enabling the `debug` mode in the console, the following output is obtained:

```bash
R3#RIP: sending  v2 update to 224.0.0.9 via Loopback0 (172.30.110.1)
RIP: build update entries
      10.0.0.0/8 via 0.0.0.0, metric 2, tag 0
      172.30.100.0/24 via 0.0.0.0, metric 1, tag 0
      172.30.200.16/28 via 0.0.0.0, metric 1, tag 0
      172.30.200.32/28 via 0.0.0.0, metric 1, tag 0
      209.165.200.0/24 via 0.0.0.0, metric 1, tag 0
RIP: sending  v2 update to 224.0.0.9 via Loopback1 (172.30.200.17)
RIP: build update entries
      10.0.0.0/8 via 0.0.0.0, metric 2, tag 0
      172.30.100.0/24 via 0.0.0.0, metric 1, tag 0
      172.30.110.0/24 via 0.0.0.0, metric 1, tag 0
      172.30.200.32/28 via 0.0.0.0, metric 1, tag 0
      209.165.200.0/24 via 0.0.0.0, metric 1, tag 0
RIP: sending  v2 update to 224.0.0.9 via Loopback2 (172.30.200.33)
RIP: build update entries
      10.0.0.0/8 via 0.0.0.0, metric 2, tag 0
      172.30.100.0/24 via 0.0.0.0, metric 1, tag 0
      172.30.110.0/24 via 0.0.0.0, metric 1, tag 0
      172.30.200.16/28 via 0.0.0.0, metric 1, tag 0
      209.165.200.0/24 via 0.0.0.0, metric 1, tag 0
RIP: sending  v2 update to 224.0.0.9 via Serial0/0/1 (209.165.200.234)
RIP: build update entries
```

#### On R2, what routes are in the RIP updates that are received from R3?

Doing the same as in the previous question, in this case we obtain:

```bash
RIP: received v2 update from 209.165.200.230 on Serial0/0/0
      172.30.0.0/16 via 0.0.0.0 in 1 hops
RIP: received v2 update from 209.165.200.234 on Serial0/0/1
      172.30.0.0/16 via 0.0.0.0 in 1 hops
```

### Task 7: Examine the Routing Tables

Use the output of the `debug ip rip` command to answer the following questions:

#### What entries are included in the RIP updates sent out from R1?

```bash
RIP: sending  v2 update to 224.0.0.9 via Serial0/0/0 (209.165.200.230)
RIP: build update entries
      172.30.1.0/24 via 0.0.0.0, metric 1, tag 0
      172.30.2.0/24 via 0.0.0.0, metric 1, tag 0
```

#### On R2, what routes are in the RIP updates that are received from R1?

```bash
RIP: received v2 update from 209.165.200.230 on Serial0/0/0
      172.30.1.0/24 via 0.0.0.0 in 1 hops
      172.30.2.0/24 via 0.0.0.0 in 1 hops
```

### Task 8

#### From R2, how many ICMP messages are successful when pinging PC1?

```bash
R2#ping 172.30.1.10

Type escape sequence to abort.
Sending 5, 100-byte ICMP Echos to 172.30.1.10, timeout is 2 seconds:
.!!!!
Success rate is 80 percent (4/5), round-trip min/avg/max = 10/13/18 ms
```

Only four out of five.

#### From R2, how many ICMP messages are successful when pinging PC4?

```bash
R2#ping 172.30.100.10

Type escape sequence to abort.
Sending 5, 100-byte ICMP Echos to 172.30.100.10, timeout is 2 seconds:
.!!!!
Success rate is 80 percent (4/5), round-trip min/avg/max = 1/10/16 ms
```

Only four out of five.

#### From PC1, is it possible to ping PC2?

Yes.

```bash
C:\>ping 172.30.2.10

Pinging 172.30.2.10 with 32 bytes of data:

Request timed out.
Reply from 172.30.2.10: bytes=32 time=1ms TTL=127
Reply from 172.30.2.10: bytes=32 time=13ms TTL=127
Reply from 172.30.2.10: bytes=32 time<1ms TTL=127

Ping statistics for 172.30.2.10:
    Packets: Sent = 4, Received = 3, Lost = 1 (25% loss),
Approximate round trip times in milli-seconds:
    Minimum = 0ms, Maximum = 13ms, Average = 4ms
```

**What is the success rate?**  
In this case it is $ 75\%$.

#### From PC1, is it possible to ping PC3?

Yes.

```bash
C:\>ping 10.1.0.10

Pinging 10.1.0.10 with 32 bytes of data:

Request timed out.
Reply from 10.1.0.10: bytes=32 time=26ms TTL=126
Reply from 10.1.0.10: bytes=32 time=1ms TTL=126
Reply from 10.1.0.10: bytes=32 time=23ms TTL=126

Ping statistics for 10.1.0.10:
    Packets: Sent = 4, Received = 3, Lost = 1 (25% loss),
Approximate round trip times in milli-seconds:
    Minimum = 1ms, Maximum = 26ms, Average = 16ms
```

**What is the success rate?**  
In this case it is $ 75\%$.

#### From PC1, is it possible to ping PC4?

```bash
C:\>ping 172.30.100.10

Pinging 172.30.100.10 with 32 bytes of data:

Reply from 172.30.100.10: bytes=32 time=26ms TTL=125
Reply from 172.30.100.10: bytes=32 time=10ms TTL=125
Reply from 172.30.100.10: bytes=32 time=19ms TTL=125
Reply from 172.30.100.10: bytes=32 time=28ms TTL=125

Ping statistics for 172.30.100.10:
    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),
Approximate round trip times in milli-seconds:
    Minimum = 10ms, Maximum = 28ms, Average = 20ms
```

**What is the success rate?**  
In this case it is $ 100\%$.

#### From PC4, is it possible to ping PC2?

Yes.

```bash
C:\>ping 172.30.2.10

Pinging 172.30.2.10 with 32 bytes of data:

Reply from 172.30.2.10: bytes=32 time=3ms TTL=125
Reply from 172.30.2.10: bytes=32 time=2ms TTL=125
Reply from 172.30.2.10: bytes=32 time=18ms TTL=125
Reply from 172.30.2.10: bytes=32 time=21ms TTL=125

Ping statistics for 172.30.2.10:
    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),
Approximate round trip times in milli-seconds:
    Minimum = 2ms, Maximum = 21ms, Average = 11ms
```

**What is the success rate?**  
In this case it is $ 100\%$.

#### From PC4, is it possible to ping PC3?

Yes.

```bash
C:\>ping 10.1.0.10

Pinging 10.1.0.10 with 32 bytes of data:

Reply from 10.1.0.10: bytes=32 time=22ms TTL=126
Reply from 10.1.0.10: bytes=32 time=6ms TTL=126
Reply from 10.1.0.10: bytes=32 time=18ms TTL=126
Reply from 10.1.0.10: bytes=32 time=9ms TTL=126

Ping statistics for 10.1.0.10:
    Packets: Sent = 4, Received = 4, Lost = 0 (0% loss),
Approximate round trip times in milli-seconds:
    Minimum = 6ms, Maximum = 22ms, Average = 13ms
```

**What is the success rate?**  
In this case it is $ 100\%$.
