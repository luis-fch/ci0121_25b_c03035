# Diffie-Hellman Key Exchange

<!-- TOC -->
* [Diffie-Hellman Key Exchange](#diffie-hellman-key-exchange)
  * [How It Works](#how-it-works)
    * [Protocol Steps](#protocol-steps)
    * [Security](#security)
  * [Implementation](#implementation)
    * [Functions](#functions)
    * [Usage](#usage)
    * [Example Output](#example-output)
    * [Note](#note)
<!-- TOC -->

The Diffie-Hellman key exchange is a cryptographic protocol that allows two
parties to establish a shared secret key over an insecure communication
channel. This shared secret can then be used for encrypted communication
without ever transmitting the secret itself.

## How It Works

### Protocol Steps

1. **Public Parameters Agreement**
   - Both parties agree on two public values:
     - `p`: A large prime number (modulus)
     - `g`: A generator (base) that is a primitive root modulo p

2. **Private Key Generation**
   - Alice generates a random private key `a` in the range [2, p-2]
   - Bob generates a random private key `b` in the range [2, p-2]
   - These private keys are never shared

3. **Public Key Computation**
   - Alice computes her public key: `A = g^a mod p`
   - Bob computes his public key: `B = g^b mod p`
   - These public keys are exchanged over the insecure channel

4. **Shared Secret Computation**
   - Alice computes the shared secret: `s = B^a mod p`
   - Bob computes the shared secret: `s = A^b mod p`
   - Both arrive at the same value: `s = g^(ab) mod p`

### Security

The security of Diffie-Hellman relies on the difficulty of the discrete
logarithm problem. Even if an attacker intercepts the public keys A and B,
they cannot efficiently compute the shared secret without knowing either
private key a or b.

## Implementation

This Go implementation demonstrates the Diffie-Hellman protocol with the following functions:

### Functions

- **`PrivateKey(p *big.Int) *big.Int`**
  - Generates a random private key in the secure range [2, p-2]
  - Uses cryptographically secure random number generation

- **`PublicKey(private, p, g *big.Int) *big.Int`**
  - Computes the public key using modular exponentiation: `g^private mod p`

- **`SharedSecret(private, publicKey, p *big.Int) *big.Int`**
  - Computes the shared secret: `publicKey^private mod p`

### Usage

Run the program:

```bash
go run main.go
```

### Example Output

```
Diffie-Hellman Key Exchange
Public parameters:
  Prime (p): 23
  Generator (g): 5

Alice:
  Private key: 6
  Public key: 8

Bob:
  Private key: 15
  Public key: 19

Shared secrets:
  Alice's computed secret: 2
  Bob's computed secret: 2

Both parties computed the same shared secret.
```

### Note

This implementation uses small values (p=23, g=5) for demonstration.
In production systems, much larger prime numbers (typically 2048 bits or more)
should be used for security.
