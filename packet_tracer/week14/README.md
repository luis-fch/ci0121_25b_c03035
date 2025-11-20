# Practical work in Packet Tracer - Week 14

## BGP.pka

In the `BGP.pka` file you can check the completion of the activities.

## QoS.pka

In the `QoS.pka` file you can check the completion of the activities.

## TCP-UDP.pka

In the `TCP-UDP.pka` file you can check the completion of the activities.

This questions were also included:

### Part 1

#### What is this called?

Multiplexing.

#### A variety of PDUs appears in the event list in the Simulation Panel. What is the meaning of the different colors?

They represent different protocols.

### Part 2, Step 1

#### Why did it take so long for the HTTP PDU to appear?

Because the connection is established first.

#### What is the section labeled?

TCP

#### Are these communications considered to be reliable?

Yes, because TCP is used.

#### Record the SRC PORT, DEST PORT, SEQUENCE NUM, and ACK NUM values

1025, 80, 0, 0 respectively.

#### Which TCP flags are set in this PDU?

SYN (FLAGS:0b00000010)

#### How are the port and sequence numbers different than before?

The ports were reversed (80, 1025), `SEQUENCE NUM` is 0

#### What information is now listed in the TCP section? How are the port and sequence numbers different from the previous two PDUs?

The ports are back to 1025 and 80, `SEQUENCE NUM` and `ACK NUM` both equal 1.

### Part 2, Step 2

#### These communications considered to be reliable?

Yes.

#### Record the SRC PORT, DEST PORT, SEQUENCE NUM, and ACK NUM

1026, 21, 0, 0 respectively.

#### What is the value in the flag field?

FLAGS:0b00000010

#### Are the port and sequence numbers different than before?

They were reversed (21, 1026) in the `Inbound PDU Details`. They remain the same in the `Outbound PDU Details`.

#### What is the message from the server?

Message:Welcome to PT Ftp server

### Part 2, Step 3

#### What is the Layer 4 protocol?

UDP.

#### Are these UDP communications considered to be reliable?

No.

#### Record the SRC PORT and DEST PORT values

1025, 53 respectively.

#### Why are there no sequence and acknowledgement numbers?

Because UDP does not establish a reliable connection.

#### How are the ports and sequence numbers different than before?

They were reversed (53, 1025).

#### What is the last section of the PDU called? What is the IP address for the name multiserver.pt.ptu?

`DNS Answer`, and the IP address is `192.168.1.254`.

### Part 2, Step 4

#### What transport layer protocol does email traffic use?

TCP.

#### Are these email communications considered to be reliable?

Yes.

#### Record the SRC PORT, DEST PORT, SEQUENCE NUM, and ACK NUM values. What is the flag field value?

1025, 25, 0, 0 and FLAGS:0b00000010 respectively.

#### How are these ports and sequence numbers different than before?

They were reversed (25, 1025).

#### How are the port and sequence numbers different from the previous two PDUs?

They go back to being 1025 and 25.

#### What email protocol is associated with TCP port 25? What protocol is associated with TCP port 110?

SMTP and POP3 respectively.
