package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// PrivateKey generates a random private key in the range [2, p-2]
func PrivateKey(p *big.Int) *big.Int {
	// Private key must be in range [2, p-2]
	maxValue := new(big.Int).Sub(p, big.NewInt(2))
	minValue := big.NewInt(2)

	// Generate random number in range [0, p-3]
	rangeSize := new(big.Int).Sub(maxValue, minValue)
	n, err := rand.Int(rand.Reader, rangeSize)
	if err != nil {
		panic(err)
	}

	// Add minValue to get a number in range [2, p-2]
	return n.Add(n, minValue)
}

// PublicKey computes the public key: g^privateKey mod p
func PublicKey(private, p, g *big.Int) *big.Int {
	return new(big.Int).Exp(g, private, p)
}

// SharedSecret computes the shared secret: publicKey^privateKey mod p
func SharedSecret(private, publicKey, p *big.Int) *big.Int {
	return new(big.Int).Exp(publicKey, private, p)
}

func main() {
	// Public parameters (agreed upon by both parties)
	p := big.NewInt(23) // Prime modulus
	g := big.NewInt(5)  // Generator

	fmt.Println("Diffie-Hellman Key Exchange")
	fmt.Printf("Public parameters:\n")
	fmt.Printf("  Prime (p): %s\n", p.String())
	fmt.Printf("  Generator (g): %s\n\n", g.String())

	// Alice generates her keys
	alicePrivate := PrivateKey(p)
	alicePublic := PublicKey(alicePrivate, p, g)

	fmt.Printf("Alice:\n")
	fmt.Printf("  Private key: %s\n", alicePrivate.String())
	fmt.Printf("  Public key: %s\n\n", alicePublic.String())

	// Bob generates his keys
	bobPrivate := PrivateKey(p)
	bobPublic := PublicKey(bobPrivate, p, g)

	fmt.Printf("Bob:\n")
	fmt.Printf("  Private key: %s\n", bobPrivate.String())
	fmt.Printf("  Public key: %s\n\n", bobPublic.String())

	// Both parties compute the shared secret
	aliceShared := SharedSecret(alicePrivate, bobPublic, p)
	bobShared := SharedSecret(bobPrivate, alicePublic, p)

	fmt.Printf("Shared secrets:\n")
	fmt.Printf("  Alice's computed secret: %s\n", aliceShared.String())
	fmt.Printf("  Bob's computed secret: %s\n\n", bobShared.String())

	if aliceShared.Cmp(bobShared) == 0 {
		fmt.Println("Both parties computed the same shared secret.")
	} else {
		fmt.Println("Shared secrets do not match.")
	}
}
