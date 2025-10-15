# Wireshark exercises - Week 8

## Exercise one

### Statement Exercise One

Open `Wireshark` and then use the `File` menu and the `Open` command to open the file `WS-Ex01.pcap`. You should see 26 packets listed.
This set of packets describes a 'conversation' between a user's client and a central server. This entire conversation happens automatically, after a user types something and hits enter. Look at the packets to answer the following questions in relation to this conversation.

#### a) What is the IP address of the client that initiates the conversation?

The IP address of the client that initiates the conversation is: `131.247.95.216`.

#### b) Use the first two packets to identify the server to be contacted. Indicate the common name and three IP addresses that can be used for the server

The common name corresponds to: `www.google.com`. The three IP addresses that can be used are: `64.233.161.99`, `64.233.161.104`, and `64.233.161.147`.

#### c) What is happening in frames 3, 4, and 5?

The TCP connection establishment process occurs via the `three-way handshake`.  
In frame 3 the client sends a `SYN` (Synchronize) packet to the server. In frame 4 the server responds with a `SYN-ACK` (Synchronize-Acknowledgment) packet. In frame 5 the client responds to the server's `SYN-ACK` with an `ACK` (Acknowledgment) packet, confirming receipt of the server's `SYN-ACK`.

#### d) What is happening in frames 6 and 7?

In frame 6 the client sends an `HTTP GET` request. In frame 7, the server acknowledges receipt of the `HTTP` request with an `ACK` packet, but as we can see in the Wireshark interface, it still hasn't sent the response with the content.

#### e) Ignore frame eight. However, for your information, frame eight is used to manage flow control

#### f) What happens in frames nine and ten? How are these two frames related?

In frame 9, the server sends the requested data (the content itself). In frame 10, the server sends the `HTTP` response with the status code `200 OK`, indicating that the `GET` request was processed successfully and that it is of type `text\html`, likely a web page.  
The two frames are related in that frame 9 contains the response data while frame 10 contains the confirmation that the request was carried out successfully.

#### g) What happens in packet 11?

In packet 11, the client acknowledges that it has correctly received the data sent by the server in the previous frames.

#### h) Once the initial set of packets has been received, the client sends a new request in packet 12. This occurs automatically without the user having to do anything. Why does this happen? See the first “hint” on the left

Hint: See the attached document titled “QuickStart Guide”; look for the appendix that describes “Hits Versus Page Views”.

This happens because the client's browser detects that the web page needs this content (`logo.gif`) to complete loading. It happens this way (without user intervention) because the browser downloads all the resources needed to render the page correctly.

#### i) What is happening in packets 13 to 22?

In packets 13 to 22 the server sends the `logo.gif` file requested in frame 12 and confirms the receipt of each fragment with `ACK` packets. In frame 22 the file transfer is confirmed with the code `200 OK`.

#### j) Explain what happens in packets 23 to 26. See the second “hint” on the left

Hint: A favicon.ico is a small graphic that can be used as an icon to identify a web page.

In packets 23 to 26 the client requests the `favicon.ico` file. This corresponds to the website's icon.

#### k) In one sentence, describe what the user was doing (reading an email? accessing a web page? FTP? Other?)

The user is accessing a web page; therefore the client makes `GET` requests for items of type `HTML`, `logo.gif`, and `favicon.ico`.

## Exercise two

### Statement Exercise Two

Open `Wireshark` and then use the `File` menu and the `Open` command to open the file `WS-Ex02.pcap`. You should see 176 packets listed.

#### a) In the first packets, the client machine looks up the common name (cname) of a website to find its IP address. What is the cname of this website? Provide two IP addresses for this website

The `cname` is: `www.yahoo.com`. Two IP addresses for this website are: `216.109.117.106` and `216.109.117.109`.

#### b) How many packets/frames are needed to receive the web page (the response to the first http request only)?

The request occurs in frame 6 and the `200 OK` response is obtained in frame 22. Therefore, `22 - 6 = 16` frames are needed.

#### c) Does this website use gzip to compress its data for sending? Does it write cookies? To answer these questions, look in the payload of the reassembled packet that represents the web page. This will be the last packet from part b) above. Check whether `Content-Encoding` is set to gzip and whether there is a `Set-Cookie` to write a cookie

The website does use `gzip` and it does write `cookies`.  
In particular:

- `Content-Encoding: gzip`
- `Set-Cookie: FPB=ol1uquj7e125v8pe; expires=Thu, 01 Jun 2006 19:00:00 GMT; path=/; domain=www.yahoo.com`
- `Set-Cookie: D=_ylh=X3oDMTFmdXFnazJsBF9TAzI3MTYxNDkEcGlkAzExNDcxMTc5NTQEdGVzdAMwBHRtcGwDaW5kZXgtY3Nz; path=/; domain=.yahoo.com`

#### d) What happens in packets 26 and 27? Do all components of a web page have to come from the same server? See the hint on the left

Hint: Your computer uses a `DNS` request to look up a `CNAME` and obtains a set of `IP` addresses (a primary address and one or more backup addresses) that can be used to contact the server.

In these packets the client performs a DNS query. Not all components of a web page must come from the same server. A web page's resources can be distributed across different servers.

#### e) In packet 37 we see another DNS query, this time for `us.i1.yimg.com`. Why does the client need to request this IP address? Didn't we receive this address in packet 26? (This is a trick question; carefully compare the two common names in packets 26 and 37)

The client needs to request it because it is a different domain than in packet 26. The address for `us.i1.yimg.com` was not received in packet 26 because that query was specific to a different domain name (`us.js2.yimg.com`).

#### f) In packet 42 we see an HTTP `Get` request and in packet 48 a new HTTP `Get` request. Why didn't the system need another DNS request before the second GET? Click on packet 42 and observe the middle window. Expand the line titled “Hypertext Transfer Protocol” and read the “Host:” line. Compare that line with the “Host:” line in packet 48

The host is the same in both the request in packet 42 and in packet 48: `us.i1.yimg.com`. Since the host did not change between the two requests, there is no need to make a new DNS query.

#### g) Examine packet 139. It is a segment of a PDU that is reassembled with several other segments in packet 160. Observe packets 141, 142, and 143. Do these three packets also form part of packet 160? What happens if a set of packets that are supposed to be reassembled do not arrive in a continuous flow or do not arrive in the proper order?

Packets 141 and 142 are not part of it, but 143 is. This can also be seen graphically in Wireshark by selecting packet 160 and observing the dashed lines to the left of the interface for 141 and 142, indicating that they are not part of the conversation. You can also see that this does not happen with 143, which appears as a line with a circle in the center.  
If a packet that is part of a PDU needed for the HTTP response does not arrive in the correct order or is lost, the receiver may wait until the missing packet is received before it can complete reassembly.

#### h) Go back to examine frames 141 and 142. Both are graphics (GIF files) from the same source IP address. How does the client know which graphic to match with each `GET` instruction? Hint: click each one and look in the middle window for the header line that begins with “Transmission Control Protocol”. What difference do you see in the header lines of the two files? Go back to the original `Get` instructions. Can you see the same difference in the `Get` instructions?

The difference in the header line of the two files lies in the fact that they use different source ports and each has its own acknowledgment (`ACK`) number:

- `142: Transmission Control Protocol, Src Port: 1225, Dst Port: 80, Seq: 3483, Ack: 25376, Len: 384`
- `141: Transmission Control Protocol, Src Port: 1226, Dst Port: 80, Seq: 3142, Ack: 15490, Len: 400`

In addition, both `GET` requests have different paths and, although the sequence numbers and ports are different, the responses are handled correctly thanks to the structure of the TCP protocol.

## Exercise three

### Statement Exercise Three

Open `Wireshark` and then use the `File` menu and the `Open` command to open the file `WS-Ex03.pcap`. You should see 22 packets listed. These packets represent two different web page requests. Packets 1 to 7 involve the request for the web page `www.yahoo.com`. Packets 8 to 22 involve the request for the web page `my.usf.edu`.

#### a) Compare the destination port of the TCP packet in frame 3 with the destination port of the TCP packet in frame 12. What difference do you observe? What does this tell you about the difference between the two requests?

The destination port in frame 3 is 80, while in frame 12 it is 443. This indicates that frame 3 uses the HTTP protocol (not secure, data not encrypted), while frame 12 uses HTTPS (secure, with encrypted data).

#### b) Explain what happens in the “iii” row below. Why are there no frames for Yahoo in row “iii”?

| Row | www.yahoo.com frames | my.usf.com frames | Brief Explanation of Activity |
|:---:|:---:|:---:|:---:|
| i) | 1-2 | 8-9 | DNS Request to find IP address for common name & DNS Response |
| ii) | 3-5 | 10-12 | Three-way handshake |
| iii) | -- | 13-20 |  |
| iv) | 6 | 21 | “Get” request for web page |
| v) | 7 | 22 | First packet from web server with web page content. |

There are no frames for Yahoo in row `iii)` because HTTP was used for that connection, which does not require the process of establishing a secure connection. Meanwhile for `my.usf.edu` HTTPS was used, so the connection requires an `SSL handshake with two way authentication and certificate`.

#### c) Look at the “Info” column in frame 6. It says: “GET / HTTP/1.1”. What is the corresponding Info field for the `my.usf.com` web request (frame 21)? Why doesn't it read the same as in frame 6?

It does not read the same because it is a secure and encrypted connection, since the HTTPS protocol is used. Because of this the `Info` section of frame 21 only shows encrypted application data.

## Exercise 4

### Statement Exercise Four

In this exercise, you will capture your computer's live traffic. Open Wireshark and use the `Capture` menu to save live traffic. Start capturing data, visit a live website (`os.ecci.ucr.ac.cr/ci0121`) using your standard Internet browser, and stop the data capture.

#### Using an approach similar to [exercise one](#exercise-one), describe the set of frames you captured

For this question the packet number and time were omitted since the capture was filtered, so the frame numbers do not necessarily follow one another and the time is not of major relevance. However, everything shown below is indeed in the order it was intercepted by the program (Wireshark).

First, communication begins with the `DNS` request. In this case the common name is `os.ecci.ucr.ac.cr/ci0121`.  
Two requests are made:  

- `192.168.100.129 192.168.100.1 DNS 88 Standard query 0xe103 A os.ecci.ucr.ac.cr OPT`
- `192.168.100.129 192.168.100.1 DNS 88 Standard query 0xaef1 HTTPS os.ecci.ucr.ac.cr OPT`

And the following responses are obtained:

- `192.168.100.1 192.168.100.129 DNS 104 Standard query response 0xe103 A os.ecci.ucr.ac.cr A 163.178.104.62 OPT`
- `192.168.100.1 192.168.100.129 DNS 136 Standard query response 0xaef1 HTTPS os.ecci.ucr.ac.cr SOA ns1.ecci.ucr.ac.cr OPT`

From this we obtain that the IP address corresponds to `163.178.104.62`.

Then the `handshakes` occur with the SSL connection:

- `192.168.100.129 163.178.104.62 TLSv1.2 665 Client Hello (SNI=os.ecci.ucr.ac.cr)`
- `192.168.100.129 163.178.104.62 TLSv1.2 663 Client Hello (SNI=os.ecci.ucr.ac.cr)`
- `163.178.104.62 192.168.100.129 TLSv1.2 3062 Server Hello, Certificate, Server Key Exchange, Server Hello Done`
- `163.178.104.62 192.168.100.129 TLSv1.2 3062 Server Hello, Certificate, Server Key Exchange, Server Hello Done`
- `192.168.100.129 163.178.104.62 TLSv1.2 192 Client Key Exchange, Change Cipher Spec, Encrypted Handshake Message`
- `192.168.100.129 163.178.104.62 TLSv1.2 192 Client Key Exchange, Change Cipher Spec, Encrypted Handshake Message`
- `163.178.104.62 192.168.100.129 TLSv1.2 340 New Session Ticket, Change Cipher Spec, Encrypted Handshake Message`
- `163.178.104.62 192.168.100.129 TLSv1.2 340 New Session Ticket, Change Cipher Spec, Encrypted Handshake Message`

And finally the encrypted information is exchanged

- `192.168.100.129 163.178.104.62 TLSv1.2 758 Application Data`
- `163.178.104.62 192.168.100.129 TLSv1.2 3471 Application Data, Application Data`
