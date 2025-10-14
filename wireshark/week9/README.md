# Wireshark exercises - Week 9

## Exercise One

### Statement Exercise One

Reconstruct the telnet session.

#### a) Who logged into 192.168.0.1?

As can be seen in frames 29 and 31, the `username` is: `fake`. While the `password` is `user`, as can be seen in frames 36 and 38.

#### b) What does the user do after logging in?

After logging in, the user pings `yahoo.com`. Then he uses the commands `ls`, followed by `ls -a` and finally `exit`.

## Exercise Two

### Statement Exercise Two

Find the difference in the files.

#### a) `massivesyn1.pcap` is a _____________ attempt

Unicast.

#### b) `massivesyn2.pcap` is a _____________ attempt

Broadcast.

## Exercise Three

### Statement Exercise Three

Scenario: You are an IT admin in UCR, you had reported that *student1* (a new student) cannot browse or mail with its laptop. After some research, *student2*, sitting next to *student1*, can browse with any problems.

Work: Compare these two capture files and state why *student1's* machine is not online.

#### a) student1 must: _________________

He should change the IP address in the first frame. This frame corresponds to a broadcast of the `ARP` protocol, and the IP should be `192.168.0.10` (the one used by student2).

## Exercise Four

### Statement Exercise Four

Chatty employees.

#### a) What kind of protocol is used?

`Microsoft Messenger Service`, known as `MSN Messenger Service`, is used. This uses the `Microsoft Notification Protocol`.  
More information: [MSNMS](https://wiki.wireshark.org/MSNMS), [Microsoft Notification Protocol](https://en.wikipedia.org/wiki/Microsoft_Notification_Protocol) and [Microsoft Messenger Service](https://en.wikipedia.org/wiki/Microsoft_Messenger_service)

#### b) Who are the chatters?

They are Brian `tesla_brian@hotmail.com` and Thomas `tesla_thomas@hotmail.com`.

#### c) What do they say about you (sysadmin)?

That I am a jerk.
